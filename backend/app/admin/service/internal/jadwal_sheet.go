// jadwal_sheet.go — sinkronisasi Jadwal Shift (roster bulanan) ke Google Sheet
// lewat Google Apps Script Web App yang terpasang di spreadsheet tujuan.
//
// Kenapa Apps Script: kredensial Google OAuth yang ada di server hanya punya
// scope drive.file (tidak bisa menulis ke spreadsheet milik user), dan Google
// Sheets API belum diaktifkan di project tersebut. Web App URL + secret
// disimpan di tabel FCL `jadwal_sheet` agar berlaku untuk semua user/browser.
package fcl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultJadwalSheetTab = "Template Export Sistem"

// Versi minimal skrip Apps Script yang aman: tidak menghapus/menulis area rumus
// "Template Export Sistem" dan menolak eksekusi tanpa e.postData (tombol Run).
const jadwalSheetMinVersion = 4

var bulanSingkatID = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

type jadwalSheetConfig struct {
	WebAppURL string
	Secret    string
	SheetName string
}

type jadwalSheetPayload struct {
	Action      string     `json:"action"`
	Secret      string     `json:"secret,omitempty"`
	SheetName   string     `json:"sheetName"`
	Month       string     `json:"month,omitempty"`
	BulanExport string     `json:"bulanExport,omitempty"`
	SourceSheet string     `json:"sourceSheet,omitempty"`
	Rows        [][]string `json:"rows,omitempty"`
}

type jadwalSheetResponse struct {
	OK       bool       `json:"ok"`
	Pong     bool       `json:"pong"`
	Version  int        `json:"version"`
	Sheet    string     `json:"sheet"`
	Template string     `json:"template"`
	Title    string     `json:"title"`
	Count    int        `json:"count"`
	Skipped  int        `json:"skipped"`
	Month    string     `json:"month"`
	Message  string     `json:"message"`
	Rows     [][]string `json:"rows"`
}

func loadJadwalSheetConfig() (jadwalSheetConfig, error) {
	cfg := jadwalSheetConfig{SheetName: defaultJadwalSheetTab}
	row, err := queryOne(`select * from "jadwal_sheet" order by id limit 1`)
	if err != nil {
		return cfg, err
	}
	if row == nil {
		return cfg, nil
	}
	cfg.WebAppURL = strings.TrimSpace(str(row["webappUrl"]))
	cfg.Secret = strings.TrimSpace(str(row["secret"]))
	if name := strings.TrimSpace(str(row["sheetName"])); name != "" {
		cfg.SheetName = name
	}
	return cfg, nil
}

// sheetMonthInfo mengubah "2026-12" menjadi label bulan Indonesia:
// "01 Des 2026" (Bulan Export) dan "Jadwal Des 2026" (Sheet sumber).
func sheetMonthInfo(month string) (bulanExport, sourceSheet string, err error) {
	month = strings.TrimSpace(month)
	t, perr := time.Parse("2006-01", month)
	if perr != nil {
		return "", "", fmt.Errorf("format bulan harus YYYY-MM (contoh 2026-12)")
	}
	label := bulanSingkatID[int(t.Month())-1] + " " + t.Format("2006")
	return "01 " + label, "Jadwal " + label, nil
}

// buildJadwalSheetRows menyusun baris untuk Apps Script:
// [Nama lengkap, Divisi, nilai hari 1..31]. Pemetaan nama pendek (kolom A)
// dilakukan di Apps Script memakai tabel AN:AO pada tab tujuan.
func buildJadwalSheetRows(roster []map[string]any) [][]string {
	rows := make([][]string, 0, len(roster))
	for _, r := range roster {
		row := make([]string, 0, 33)
		row = append(row, strings.TrimSpace(str(r["Nama"])), strings.TrimSpace(str(r["Divisi"])))
		for d := 1; d <= 31; d++ {
			row = append(row, strings.TrimSpace(str(r[fmt.Sprintf("%d", d)])))
		}
		rows = append(rows, row)
	}
	return rows
}

func snippetBytes(raw []byte, limit int) string {
	s := strings.TrimSpace(string(raw))
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "..."
}

// appsScriptHTMLMessage menjelaskan balasan HTML dari Apps Script (biasanya
// halaman login/izin atau "Script function not found") dengan langkah perbaikan.
func appsScriptHTMLMessage(status int, raw []byte) string {
	text := strings.TrimSpace(string(raw))
	lower := strings.ToLower(text)
	if !strings.Contains(lower, "<html") && !strings.Contains(lower, "<!doctype html") {
		return ""
	}
	title := ""
	if i := strings.Index(lower, "<title>"); i >= 0 {
		rest := text[i+len("<title>"):]
		if j := strings.Index(strings.ToLower(rest), "</title>"); j >= 0 {
			title = strings.TrimSpace(html.UnescapeString(rest[:j]))
			if len(title) > 160 {
				title = title[:160] + "..."
			}
		}
	}
	detail := ""
	for _, marker := range []string{
		"Script function not found",
		"Authorization is required",
		"Authorization required",
		"You need permission",
		"Sorry, unable to open",
		"The script completed but did not return anything",
		"Sign in",
	} {
		if strings.Contains(lower, strings.ToLower(marker)) {
			detail = marker
			break
		}
	}
	msg := fmt.Sprintf("Web App Apps Script membalas halaman HTML (HTTP %d), bukan JSON", status)
	if title != "" {
		msg += fmt.Sprintf(": %q", title)
	}
	if detail != "" {
		msg += fmt.Sprintf(" — terdeteksi: %s", detail)
	}
	msg += ". Pastikan URL berakhiran /exec, deployment bertipe Web app dengan Execute as: Me dan Who has access: Anyone, buka URL /exec di browser sebagai pemilik untuk menyetujui izin, lalu Deploy ulang versi terbaru (Manage deployments → Edit → New version)."
	return msg
}

// callJadwalSheet mengirim payload ke Apps Script Web App dan membaca JSON
// balasannya. Content-Type text/plain dipakai agar tidak memicu preflight.
func callJadwalSheet(cfg jadwalSheetConfig, payload jadwalSheetPayload) (jadwalSheetResponse, error) {
	var out jadwalSheetResponse
	if cfg.WebAppURL == "" {
		return out, fmt.Errorf("URL Web App Apps Script belum diisi; buka Setelan Google Sheet di halaman Jadwal Shift")
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return out, err
	}
	req, err := http.NewRequest(http.MethodPost, cfg.WebAppURL, bytes.NewReader(body))
	if err != nil {
		return out, fmt.Errorf("URL Web App tidak valid: %v", err)
	}
	req.Header.Set("Content-Type", "text/plain;charset=utf-8")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return out, fmt.Errorf("gagal menghubungi Apps Script: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return out, fmt.Errorf("gagal membaca respons Apps Script: %v", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if msg := appsScriptHTMLMessage(resp.StatusCode, raw); msg != "" {
			return out, fmt.Errorf("%s", msg)
		}
		return out, fmt.Errorf("Apps Script membalas HTTP %d: %s", resp.StatusCode, snippetBytes(raw, 300))
	}
	if msg := appsScriptHTMLMessage(resp.StatusCode, raw); msg != "" {
		return out, fmt.Errorf("%s", msg)
	}
	if err := json.Unmarshal(bytes.TrimSpace(raw), &out); err != nil {
		return out, fmt.Errorf("respons Apps Script bukan JSON (HTTP %d): %s", resp.StatusCode, snippetBytes(raw, 300))
	}
	if !out.OK {
		msg := strings.TrimSpace(out.Message)
		if msg == "" {
			msg = "tidak diketahui"
		}
		return out, fmt.Errorf("Apps Script menolak: %s", msg)
	}
	return out, nil
}

func syncJadwalSheet(month string) (map[string]any, error) {
	month = strings.TrimSpace(month)
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	bulanExport, sourceSheet, err := sheetMonthInfo(month)
	if err != nil {
		return nil, err
	}
	cfg, err := loadJadwalSheetConfig()
	if err != nil {
		return nil, err
	}
	if _, err := ensureJadwalSheetVersion(cfg); err != nil {
		return nil, err
	}
	roster, err := queryAll(`select * from "jadwalroster" where "Bulan" = $1 order by id`, month)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca jadwal roster: %v", err)
	}
	rows := buildJadwalSheetRows(roster)
	res, err := callJadwalSheet(cfg, jadwalSheetPayload{
		Action:      "sync",
		Secret:      cfg.Secret,
		SheetName:   cfg.SheetName,
		Month:       month,
		BulanExport: bulanExport,
		SourceSheet: sourceSheet,
		Rows:        rows,
	})
	if err != nil {
		return nil, err
	}
	sheet := strings.TrimSpace(res.Sheet)
	if sheet == "" {
		sheet = sourceSheet
	}
	template := strings.TrimSpace(res.Template)
	if template == "" {
		template = cfg.SheetName
	}
	return map[string]any{
		"ok":          true,
		"month":       month,
		"sheet":       sheet,
		"template":    template,
		"count":       res.Count,
		"skipped":     res.Skipped,
		"bulanExport": bulanExport,
		"sourceSheet": sourceSheet,
	}, nil
}

func handleJadwalSheetSync(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Month string `json:"month"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeError(w, fmt.Errorf("body permintaan tidak valid"))
		return
	}
	out, err := syncJadwalSheet(req.Month)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// ensureJadwalSheetVersion melakukan ping dan menolak skrip Apps Script lama
// yang belum mengenal pengaman anti-hapus-rumus (versi < 3).
func ensureJadwalSheetVersion(cfg jadwalSheetConfig) (jadwalSheetResponse, error) {
	ping, err := callJadwalSheet(cfg, jadwalSheetPayload{
		Action:    "ping",
		Secret:    cfg.Secret,
		SheetName: cfg.SheetName,
	})
	if err != nil {
		return ping, err
	}
	if ping.Version < jadwalSheetMinVersion {
		return ping, fmt.Errorf(
			"skrip Apps Script di spreadsheet masih versi lama (v%d, minimal v%d); buka Setelan Sheet, salin ulang skrip terbaru, lalu Deploy ulang Web App",
			ping.Version, jadwalSheetMinVersion,
		)
	}
	return ping, nil
}

// pullJadwalSheet mengambil isi tab "Template Export Sistem" (nilai terhitung
// untuk bulan terpilih) dari Google Sheet dan mengembalikan barisnya ke frontend.
//
// Sebelum action "pull", lakukan ping untuk memastikan skrip Apps Script yang
// terpasang sudah versi terbaru dan tidak menulis/menghapus area rumus.
func pullJadwalSheet(month string) (map[string]any, error) {
	month = strings.TrimSpace(month)
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	if _, _, err := sheetMonthInfo(month); err != nil {
		return nil, err
	}
	cfg, err := loadJadwalSheetConfig()
	if err != nil {
		return nil, err
	}
	if _, err := ensureJadwalSheetVersion(cfg); err != nil {
		return nil, err
	}
	res, err := callJadwalSheet(cfg, jadwalSheetPayload{
		Action:    "pull",
		Secret:    cfg.Secret,
		SheetName: cfg.SheetName,
		Month:     month,
	})
	if err != nil {
		return nil, err
	}
	if len(res.Rows) == 0 {
		return nil, fmt.Errorf("tab %q belum berisi data jadwal", cfg.SheetName)
	}
	sheet := strings.TrimSpace(res.Sheet)
	if sheet == "" {
		sheet = cfg.SheetName
	}
	return map[string]any{
		"ok":    true,
		"month": month,
		"sheet": sheet,
		"count": len(res.Rows),
		"rows":  res.Rows,
	}, nil
}

func handleJadwalSheetPull(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Month string `json:"month"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeError(w, fmt.Errorf("body permintaan tidak valid"))
		return
	}
	out, err := pullJadwalSheet(req.Month)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func handleJadwalSheetTest(w http.ResponseWriter, _ *http.Request) {
	cfg, err := loadJadwalSheetConfig()
	if err != nil {
		writeError(w, err)
		return
	}
	res, err := callJadwalSheet(cfg, jadwalSheetPayload{
		Action:    "ping",
		Secret:    cfg.Secret,
		SheetName: cfg.SheetName,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	sheet := strings.TrimSpace(res.Sheet)
	if sheet == "" {
		sheet = cfg.SheetName
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"sheet":   sheet,
		"title":   strings.TrimSpace(res.Title),
		"version": res.Version,
	})
}
