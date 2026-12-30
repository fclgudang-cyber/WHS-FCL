// Package fcl — backend FCL yang kini berjalan di dalam admin-service.
// Tidak ada lagi service/docker terpisah; rute /api/*, /iclock/* dan /fp
// dilayankan olehadmin-service pada port FCL_ADDR (default 6905).
package fcl

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func router(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case p == "/api/health":
		handleHealth(w, r)
	case p == "/api/fingerprint-webhook", p == "/fp":
		handleFingerprintWebhook(w, r)
	case p == "/api/fingerprint-check":
		handleFingerprintSignal(w, r)
	case p == "/api/wa/send", p == "/api/wa/groups":
		handleWaProxy(w, r)
	case p == "/api/wa-webhook":
		handleWaWebhook(w, r)
	case p == "/api/jadwal-shift/sheet-sync" && r.Method == http.MethodPost:
		handleJadwalSheetSync(w, r)
	case p == "/api/jadwal-shift/sheet-pull" && r.Method == http.MethodPost:
		handleJadwalSheetPull(w, r)
	case p == "/api/jadwal-shift/sheet-test" && r.Method == http.MethodPost:
		handleJadwalSheetTest(w, r)
	case p == "/api/file/upload" && r.Method == http.MethodPost:
		handleFileUpload(w, r)
	case strings.HasPrefix(p, "/api/files/pettycash/"):
		handleFileDownload(w, r)
	case strings.HasPrefix(p, "/api/files/kebersihan/"):
		handleKebersihanFileDownload(w, r)
	case p == "/iclock/cdata":
		handleADMS(w, r)
	case strings.HasPrefix(p, "/api/tables/"):
		table := tableName(r)
		switch r.Method {
		case http.MethodGet:
			handleList(w, r, table)
		case http.MethodPost:
			handleInsert(w, r, table)
		case http.MethodPut:
			handleUpsert(w, r, table)
		case http.MethodPatch:
			handleUpdate(w, r, table)
		case http.MethodDelete:
			handleDelete(w, r, table)
		default:
			writeJSON(w, 405, map[string]any{"message": "method not allowed"})
		}
	default:
		writeJSON(w, 404, map[string]any{"message": "endpoint tidak ditemukan"})
	}
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	if _, err := db.Exec("select 1"); err != nil {
		writeJSON(w, 500, map[string]any{"ok": false, "db": "down", "message": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "db": "up"})
}

// Handler mengembalikan HTTP handler FCL dengan JWT utama + CORS.
func Handler() http.Handler {
	return withCORS(requireJWT(router))
}

// webhookRouter hanya membuka endpoint mesin fingerprint (tanpa JWT).
func webhookRouter(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case p == "/api/health":
		handleHealth(w, r)
	case p == "/fp", p == "/api/fingerprint-webhook":
		handleFingerprintWebhook(w, r)
	case p == "/api/fingerprint-check":
		handleFingerprintSignal(w, r)
	case p == "/iclock/cdata":
		handleADMS(w, r)
	default:
		writeJSON(w, 404, map[string]any{"message": "endpoint webhook tidak ditemukan"})
	}
}

func WebhookHandler() http.Handler {
	return withCORS(webhookRouter)
}

// Init menyiapkan koneksi DB dan menerapkan seluruh schema FCL.
func Init(dsn string) error {
	if dsn == "" {
		dsn = "host=postgres port=5432 user=postgres password=*Abcd123456 dbname=ghost_wms sslmode=disable"
	}
	if err := openDB(dsn); err != nil {
		return err
	}
	// WhatsApp Gateway disimpan di DB agar semua user/browser memakai konfigurasi yang sama.
	if err := ensureFclTable("wa_gateway"); err != nil {
		return err
	}
	if err := ensureFclTable("wa_webhook_log"); err != nil {
		return err
	}
	if err := ensureFclTable("fcl_adms_log"); err != nil {
		return err
	}
	if err := ensureFclTable("absensi_log"); err != nil {
		return err
	}
	// Daftar alasan dropdown Instruksi Perbantu (bisa ditambah dari UI).
	if err := ensureFclTable("instruksiperbantualasan"); err != nil {
		return err
	}
	if _, err := db.Exec(`alter table instruksiperbantualasan add column if not exists alasan text`); err != nil {
		return err
	}
	// Konfigurasi sinkronisasi Jadwal Shift ke Google Sheet (Apps Script Web App).
	if err := ensureFclTable("jadwal_sheet"); err != nil {
		return err
	}
	for _, col := range []string{"webappUrl", "secret", "sheetName"} {
		if _, err := db.Exec(fmt.Sprintf(
			`alter table jadwal_sheet add column if not exists %s text`, quoteIdent(col),
		)); err != nil {
			return err
		}
	}
	// Kolom tabel log webhook dibuat eksplisit karena penulisannya dilakukan
	// langsung lewat db.Exec (bukan prepareRow yang menambah kolom otomatis).
	for _, col := range []string{"event", "body", "quoted_body", "note", "from"} {
		if _, err := db.Exec(fmt.Sprintf(
			`alter table wa_webhook_log add column if not exists %s text`, quoteIdent(col),
		)); err != nil {
			return err
		}
	}
	for _, col := range []string{"method", "query", "body", "ip"} {
		if _, err := db.Exec(fmt.Sprintf(
			`alter table fcl_adms_log add column if not exists %s text`, quoteIdent(col),
		)); err != nil {
			return err
		}
	}
	// Aplikasi Report Kebersihan & Maintenance Warehouse.
	if err := initKebersihan(); err != nil {
		return err
	}
	// absensi_log menyimpan satu baris per log absensi (ADMS maupun webhook),
	// lengkap dengan nama/divisi yang sudah dipetakan ke master Karyawan.
	for _, col := range []string{"tanggal", "jam", "fingerprintId", "nama", "divisi", "device", "verify", "state", "sumber"} {
		if _, err := db.Exec(fmt.Sprintf(
			`alter table absensi_log add column if not exists %s text`, quoteIdent(col),
		)); err != nil {
			return err
		}
	}
	return nil
}

// Start menjalankan dua listener:
//   - FCL_ADDR (default :6905): seluruh API FCL dengan JWT utama.
//   - FCL_WEBHOOK_ADDR (default :80): khusus webhook/ADMS fingerprint tanpa JWT.
func Start() ([]*http.Server, error) {
	if err := Init(os.Getenv("DATABASE_URL")); err != nil {
		return nil, err
	}
	type listener struct {
		name    string
		addr    string
		handler http.Handler
	}
	fclAddr := os.Getenv("FCL_ADDR")
	if fclAddr == "" {
		fclAddr = ":6905"
	}
	webhookAddr := os.Getenv("FCL_WEBHOOK_ADDR")
	if webhookAddr == "" {
		webhookAddr = ":80"
	}
	listeners := []listener{
		{"fcl", fclAddr, Handler()},
		{"fingerprint-webhook", webhookAddr, WebhookHandler()},
	}
	servers := make([]*http.Server, 0, len(listeners))
	for _, l := range listeners {
		srv := &http.Server{
			Addr:              l.addr,
			Handler:           l.handler,
			ReadHeaderTimeout: 10 * time.Second,
		}
		servers = append(servers, srv)
		go func(name, addr string, srv *http.Server) {
			log.Printf("fcl %s listening on %s", name, addr)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("fcl %s (%s) berhenti: %v", name, addr, err)
			}
		}(l.name, l.addr, srv)
	}
	return servers, nil
}

// Stop menghentikan semua listener FCL secara graceful.
func Stop(servers []*http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, srv := range servers {
		if srv != nil {
			_ = srv.Shutdown(ctx)
		}
	}
}
