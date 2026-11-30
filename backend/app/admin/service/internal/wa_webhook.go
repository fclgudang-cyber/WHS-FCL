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

// ID transaksi Petty Cash berupa UUID, jadi kode PC-<id> diambil utuh.
var pcCodeRegex = regexp.MustCompile(`(?i)PC-([0-9A-Za-z_-]{6,})`)

func logWaWebhook(event, body, quoted, from, note string) {
	_, _ = db.Exec(
		`insert into wa_webhook_log (event, body, quoted_body, "from", note, "createdAt") values ($1,$2,$3,$4,$5,$6)`,
		event, body, quoted, from, note, time.Now().Format(time.RFC3339),
	)
}

// findString mencari key secara rekursif karena GoWA bisa membungkus payload
// di level berbeda tergantung versi/event.
func findString(v any, keys ...string) string {
	switch x := v.(type) {
	case map[string]any:
		for _, key := range keys {
			if s, ok := x[key].(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
		for _, child := range x {
			if s := findString(child, keys...); s != "" {
				return s
			}
		}
	case []any:
		for _, child := range x {
			if s := findString(child, keys...); s != "" {
				return s
			}
		}
	}
	return ""
}

func findBool(v any, key string) bool {
	switch x := v.(type) {
	case map[string]any:
		if b, ok := x[key].(bool); ok {
			return b
		}
		for _, child := range x {
			if findBool(child, key) {
				return true
			}
		}
	case []any:
		for _, child := range x {
			if findBool(child, key) {
				return true
			}
		}
	}
	return false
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

	var evt map[string]any
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&evt); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"success": false, "message": "invalid payload: " + err.Error()})
		return
	}

	event := findString(evt, "event")
	body := findString(evt, "body", "text", "message")
	quoted := findString(evt, "quoted_body", "quotedMessage", "quoted")
	from := findString(evt, "from", "from_name", "sender")
	fromMe := findBool(evt, "is_from_me")
	logWaWebhook(event, body, quoted, from, "received")

	if !strings.HasPrefix(strings.ToLower(event), "message") {
		logWaWebhook(event, body, quoted, from, "ignored: event")
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "ignored"})
		return
	}

	// GOWA menandai pesan dari nomor tertaut (termasuk balasan user sendiri)
	// sebagai is_from_me=true, jadi tidak boleh diabaikan. Yang dicegah adalah
	// notifikasi keluar kita sendiri: teksnya panjang, bukan balasan singkat.
	text := strings.ToLower(strings.TrimSpace(body))
	isPaidReply := text == "bayar" || text == "lunas" || text == "paid" ||
		strings.HasPrefix(text, "bayar pc") || strings.HasPrefix(text, "lunas pc")
	if !isPaidReply {
		logWaWebhook(event, body, quoted, from, "ignored: bukan balasan bayar")
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "ignored"})
		return
	}
	_ = fromMe

	match := pcCodeRegex.FindStringSubmatch(quoted + " " + body)
	trxID := ""
	if len(match) >= 2 {
		trxID = match[1]
	} else {
		rows, err := queryAll(`select id::text as id from pettycash where coalesce("statusBayar",'') <> 'Lunas' order by "createdAt" desc limit 2`)
		if err == nil && len(rows) == 1 {
			trxID = String(rows[0]["id"])
		}
	}
	if trxID == "" {
		logWaWebhook(event, body, quoted, from, "kode tidak ditemukan / >1 transaksi pending")
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "kode transaksi tidak ditemukan"})
		return
	}

	res, err := db.Exec(`update pettycash set "statusBayar" = $1 where id::text = $2`, "Lunas", trxID)
	if err != nil {
		logWaWebhook(event, body, quoted, from, "error: "+err.Error())
		writeJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "message": err.Error()})
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		logWaWebhook(event, body, quoted, from, "transaksi tidak ditemukan: "+trxID)
		writeJSON(w, http.StatusOK, map[string]any{"success": false, "message": "transaksi PC-" + trxID + " tidak ditemukan"})
		return
	}

	logWaWebhook(event, body, quoted, from, "LUNAS: "+trxID)
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "PC-" + trxID + " ditandai Lunas",
		"id":      trxID,
		"from":    from,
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
