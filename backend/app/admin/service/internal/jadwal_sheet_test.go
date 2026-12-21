package fcl

import (
	"strings"
	"testing"
)

func TestSheetMonthInfo(t *testing.T) {
	cases := []struct {
		month  string
		export string
		source string
	}{
		{"2026-12", "01 Des 2026", "Jadwal Des 2026"},
		{"2027-01", "01 Jan 2027", "Jadwal Jan 2027"},
		{"2027-08", "01 Agu 2027", "Jadwal Agu 2027"},
		{"2027-10", "01 Okt 2027", "Jadwal Okt 2027"},
	}
	for _, c := range cases {
		export, source, err := sheetMonthInfo(c.month)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", c.month, err)
		}
		if export != c.export || source != c.source {
			t.Fatalf("%s: got (%q, %q), want (%q, %q)", c.month, export, source, c.export, c.source)
		}
	}
	if _, _, err := sheetMonthInfo("12-2026"); err == nil {
		t.Fatal("expected error for invalid month format")
	}
}

func TestAppsScriptHTMLMessage(t *testing.T) {
	msg := appsScriptHTMLMessage(200, []byte(`<!DOCTYPE html><html><head><title>Error</title></head><body>Script function not found: doPost</body></html>`))
	if !strings.Contains(msg, "halaman HTML") || !strings.Contains(msg, "Script function not found") {
		t.Fatalf("unexpected message: %q", msg)
	}
	if msg := appsScriptHTMLMessage(200, []byte(`{"ok":true}`)); msg != "" {
		t.Fatalf("JSON must not be treated as HTML: %q", msg)
	}
}

func TestBuildJadwalSheetRows(t *testing.T) {
	roster := []map[string]any{
		{"Nama": " Ardiaz Julian ", "Divisi": " Marketplace ", "1": "PAGI", "2": "OFF", "31": "MALAM"},
	}
	rows := buildJadwalSheetRows(roster)
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	row := rows[0]
	if len(row) != 33 {
		t.Fatalf("got %d columns, want 33 (nama + divisi + 31 hari)", len(row))
	}
	if row[0] != "Ardiaz Julian" || row[1] != "Marketplace" {
		t.Fatalf("unexpected identity columns: %v", row[:2])
	}
	if row[2] != "PAGI" || row[3] != "OFF" || row[32] != "MALAM" {
		t.Fatalf("unexpected day columns: d1=%q d2=%q d31=%q", row[2], row[3], row[32])
	}
	if row[4] != "" || row[31] != "" {
		t.Fatalf("expected blank days to be empty strings, got d3=%q d30=%q", row[4], row[31])
	}
}
