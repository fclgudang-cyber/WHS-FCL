package fcl

import (
	"testing"
)

func TestParseADMSAttlogDirection(t *testing.T) {
	body := "84\t2026-12-02 08:25:44\t0\t1\t\t0\t0\t\n" +
		"31\t2026-12-01 18:46:36\t1\t1\t\t0\t0\t\n" +
		"OPLOG 3 0 2026-12-02 08:25:42 door break 0 0 0\n"

	got := parseADMSAttlog(body)
	if len(got) != 2 {
		t.Fatalf("record count = %d, want 2 (OPLOG harus diabaikan): %#v", len(got), got)
	}

	cases := []struct{ fp, tanggal, jam, tipe string }{
		{"84", "2026-12-02", "08:25:44", "IN"},
		{"31", "2026-12-01", "18:46:36", "OUT"},
	}
	for i, want := range cases {
		r := got[i]
		if str(r["fingerprintId"]) != want.fp || str(r["tanggal"]) != want.tanggal ||
			str(r["jam"]) != want.jam || str(r["tipe"]) != want.tipe {
			t.Errorf("record %d = %#v, want fp=%s tanggal=%s jam=%s tipe=%s",
				i, r, want.fp, want.tanggal, want.jam, want.tipe)
		}
	}
}

func TestParseADMSAttlogSpaceSeparatedFallback(t *testing.T) {
	body := "84 2026-12-02 08:25:44 0 1 0 0\n"
	got := parseADMSAttlog(body)
	if len(got) != 1 {
		t.Fatalf("record count = %d, want 1: %#v", len(got), got)
	}
	if got[0]["tipe"] != "IN" || str(got[0]["jam"]) != "08:25:44" {
		t.Errorf("fallback record = %#v, want IN 08:25:44", got[0])
	}
}
