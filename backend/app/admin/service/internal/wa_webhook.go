// wa_webhook.go — menerima pesan masuk dari GoWA.
// Balasan "Bayar" pada notifikasi Petty Cash menandai transaksi menjadi Lunas.
package fcl

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
)

var pcCodeRegex = regexp.MustCompile(`(?i)PC-(\d+)`)

type waWebhookPayload struct {
	Body        string `json:"body"`
	QuotedBody  string `json:"quoted_body"`
	From        string `json:"from"`
	FromName    string `json:"from_name"`
	ID          string `json:"id"`
	IsFromMe    bool   `json:"is_from_me"`
}

type waWebhookEvent struct {
	Event    string            `json:"event"`
	DeviceID string            `json:"device_id"`
	Payload  waWebhookPayload  `json:"payload"`
}

func handleWaWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"success": false, "message": "method not allowed"})
		return
	}
	if secret := os.Getenv("WA_WEBHOOK_SECRET"); secret != "" {
		provided := r.URL.Query().Get("secret")
		if provided == "" {
			provided = r.Header.Get("X-Webhook-Secret")
		}
		if provided != secret {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"success": false, "message": "invalid webhook secret"})
			return
		}
	}

	var evt waWebhookEvent
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&evt); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"success": false, "message": "invalid payload: " + err.Error()})
		return
	}
	if evt.Event != "message" || evt.Payload.IsFromMe {
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "ignored"})
		return
	}

	text := strings.ToLower(strings.TrimSpace(evt.Payload.Body))
	if !strings.Contains(text, "bayar") && !strings.Contains(text, "lunas") && !strings.Contains(text, "paid") {
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "ignored"})
		return
	}

	// Kode bisa berasal dari balasan (quoted_body) atau ditulis langsung: Bayar PC-123.
	match := pcCodeRegex.FindStringSubmatch(evt.Payload.QuotedBody + " " + evt.Payload.Body)
	if len(match) < 2 {
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "kode transaksi tidak ditemukan"})
		return
	}
	trxID := match[1]

	res, err := db.Exec(`update pettycash set "statusBayar" = $1 where id::text = $2`, "Lunas", trxID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "message": err.Error()})
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"success": false, "message": "transaksi PC-" + trxID + " tidak ditemukan"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "PC-" + trxID + " ditandai Lunas",
		"id":      trxID,
		"from":    evt.Payload.From,
	})
}
