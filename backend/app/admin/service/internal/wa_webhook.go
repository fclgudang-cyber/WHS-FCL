// wa_webhook.go — menerima pesan masuk dari GoWA.
// Balasan "Bayar" pada notifikasi Petty Cash menandai transaksi menjadi Lunas.
package fcl

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// ID transaksi Petty Cash berupa UUID (mis. 77904492-285f-4d4d-b6e1-209aa5f942b7),
// jadi kode PC-<id> harus diambil utuh, bukan hanya digit pertamanya.
var pcCodeRegex = regexp.MustCompile(`(?i)PC-([0-9A-Za-z_-]{6,})`)

type waWebhookPayload struct {
	Body       string `json:"body"`
	Text       string `json:"text"`
	QuotedBody string `json:"quoted_body"`
	From       string `json:"from"`
	FromName   string `json:"from_name"`
	ID         string `json:"id"`
	IsFromMe   bool   `json:"is_from_me"`
}

type waWebhookEvent struct {
	Event    string           `json:"event"`
	DeviceID string           `json:"device_id"`
	Payload  waWebhookPayload `json:"payload"`
}

func logWaWebhook(event, body, quoted, from, note string) {
	_, _ = db.Exec(
		`insert into wa_webhook_log (event, body, quoted_body, "from", note, "createdAt") values ($1,$2,$3,$4,$5,$6)`,
		event, body, quoted, from, note, time.Now().Format(time.RFC3339),
	)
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

	body := strings.TrimSpace(evt.Payload.Body)
	if body == "" {
		body = strings.TrimSpace(evt.Payload.Text)
	}
	logWaWebhook(evt.Event, body, evt.Payload.QuotedBody, evt.Payload.From, "received")

	if evt.Payload.IsFromMe || !strings.HasPrefix(strings.ToLower(evt.Event), "message") {
		logWaWebhook(evt.Event, body, evt.Payload.QuotedBody, evt.Payload.From, "ignored: event/from_me")
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "ignored"})
		return
	}

	text := strings.ToLower(body)
	if !strings.Contains(text, "bayar") && !strings.Contains(text, "lunas") && !strings.Contains(text, "paid") {
		logWaWebhook(evt.Event, body, evt.Payload.QuotedBody, evt.Payload.From, "ignored: bukan kata bayar")
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "ignored"})
		return
	}

	// Kode bisa berasal dari balasan (quoted_body) atau ditulis langsung: Bayar PC-123.
	match := pcCodeRegex.FindStringSubmatch(evt.Payload.QuotedBody + " " + body)
	trxID := ""
	if len(match) >= 2 {
		trxID = match[1]
	} else {
		// Fallback: kalau hanya ada satu transaksi belum lunas, tandai itu.
		rows, err := queryAll(`select id::text as id from pettycash where coalesce("statusBayar",'') <> 'Lunas' order by "createdAt" desc limit 2`)
		if err == nil && len(rows) == 1 {
			trxID = String(rows[0]["id"])
		}
	}
	if trxID == "" {
		logWaWebhook(evt.Event, body, evt.Payload.QuotedBody, evt.Payload.From, "kode tidak ditemukan / >1 transaksi pending")
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "kode transaksi tidak ditemukan"})
		return
	}

	res, err := db.Exec(`update pettycash set "statusBayar" = $1 where id::text = $2`, "Lunas", trxID)
	if err != nil {
		logWaWebhook(evt.Event, body, evt.Payload.QuotedBody, evt.Payload.From, "error: "+err.Error())
		writeJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "message": err.Error()})
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		logWaWebhook(evt.Event, body, evt.Payload.QuotedBody, evt.Payload.From, "transaksi tidak ditemukan: "+trxID)
		writeJSON(w, http.StatusOK, map[string]any{"success": false, "message": "transaksi PC-" + trxID + " tidak ditemukan"})
		return
	}

	logWaWebhook(evt.Event, body, evt.Payload.QuotedBody, evt.Payload.From, "LUNAS: "+trxID)
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "PC-" + trxID + " ditandai Lunas",
		"id":      trxID,
		"from":    evt.Payload.From,
	})
}

func String(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}
