// kebersihan.go — skema, contoh data, dan pelayanan file untuk aplikasi
// "Report Kebersihan & Maintenance Warehouse" (menu Organisasi & SDM).
package fcl

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func ensureKebersihanTable(table string, cols []string) error {
	if err := ensureFclTable(table); err != nil {
		return err
	}
	for _, col := range cols {
		if _, err := db.Exec(fmt.Sprintf(
			`alter table %s add column if not exists %s text`, quoteIdent(table), quoteIdent(col),
		)); err != nil {
			return err
		}
	}
	return nil
}

func initKebersihan() error {
	tables := []struct {
		name string
		cols []string
	}{
		{"kebersihan_warehouse", []string{"nama", "kode", "alamat", "status"}},
		{"kebersihan_area", []string{"warehouseId", "nama", "kategori", "urutan", "status"}},
		{"kebersihan_aset", []string{"warehouseId", "areaId", "nama", "kode", "kategori", "lokasi", "status"}},
		{"kebersihan_ceklist_item", []string{"jenis", "nama", "urutan", "aktif"}},
		{"kebersihan_user", []string{"nama", "peran", "warehouseId", "kontak", "aktif", "karyawanId"}},
		{"kebersihan_report", []string{
			"jenis", "nomor", "tanggal", "jam", "petugas", "warehouseId", "warehouseNama",
			"areaId", "areaNama", "ceklistJson", "catatan", "fotoJson", "status", "skor",
			"supervisor", "catatanSupervisor", "verifiedAt",
		}},
		{"kebersihan_tiket", []string{
			"nomor", "tanggal", "jam", "pelapor", "warehouseId", "warehouseNama", "areaId",
			"areaNama", "asetId", "asetNama", "judul", "deskripsi", "prioritas", "teknisi",
			"target", "jenis", "jadwal", "tanggalJatuhTempo", "tindakan", "sukuCadang", "biaya",
			"status", "fotoSebelumJson", "fotoSesudahJson", "catatanVerifikasi", "reportId",
			"selesaiAt", "dibuatOleh",
		}},
		{"kebersihan_tiket_log", []string{"tiketId", "status", "oleh", "catatan"}},
		{"kebersihan_preventif", []string{
			"nama", "warehouseId", "warehouseNama", "areaId", "areaNama", "asetId", "asetNama",
			"jadwal", "tanggalMulai", "tanggalBerikutnya", "teknisi", "keterangan", "aktif",
		}},
	}
	for _, t := range tables {
		if err := ensureKebersihanTable(t.name, t.cols); err != nil {
			return err
		}
	}
	if err := seedKebersihan(); err != nil {
		return err
	}
	return ensureSecurityKebersihanItems()
}

// ensureSecurityKebersihanItems memastikan item ceklist default untuk jenis
// "Security" tersedia, termasuk pada database yang sudah berisi data seed lama.
func ensureSecurityKebersihanItems() error {
	var n int
	row, err := queryOne(`select count(*)::int as n from kebersihan_ceklist_item where jenis = 'Security'`)
	if err == nil && row != nil {
		switch v := row["n"].(type) {
		case int64:
			n = int(v)
		case float64:
			n = int(v)
		}
	}
	if n > 0 {
		return nil
	}
	items := []string{
		"Pos security bersih dan tertata",
		"Pintu dan gerbang terkunci aman",
		"CCTV dan lampu penerangan berfungsi",
		"Area parkir dan loading dock aman",
		"Tidak ada orang/tamu tidak dikenal",
		"Buku tamu dan log jaga terisi",
		"APAR dan jalur evakuasi tidak terhalang",
	}
	for i, name := range items {
		if _, err := db.Exec(`insert into kebersihan_ceklist_item ("jenis","nama","urutan","aktif","createdAt")
			values ($1,$2,$3,$4, now()::text)`, "Security", name, fmt.Sprintf("%d", i+1), "1"); err != nil {
			return err
		}
	}
	return nil
}

func tableCount(table string) (int, error) {
	row, err := queryOne(fmt.Sprintf(`select count(*)::int as n from %s`, quoteIdent(table)))
	if err != nil || row == nil {
		return 0, err
	}
	switch v := row["n"].(type) {
	case int64:
		return int(v), nil
	case float64:
		return int(v), nil
	}
	return 0, nil
}

func seedKebersihan() error {
	n, err := tableCount("kebersihan_warehouse")
	if err != nil || n > 0 {
		return err
	}
	// ── Master warehouse ──
	var whID string
	if err := db.QueryRow(`insert into kebersihan_warehouse ("nama","kode","alamat","status","createdAt")
		values ($1,$2,$3,$4, now()::text) returning id::text`,
		"Gudang Utama FCL", "WH-01", "Jl. Gudang Raya No. 1", "Aktif").Scan(&whID); err != nil {
		return err
	}
	if _, err := db.Exec(`insert into kebersihan_warehouse ("nama","kode","alamat","status","createdAt")
		values ($1,$2,$3,$4, now()::text)`,
		"Gudang Distributor", "WH-02", "Jl. Distribusi No. 2", "Aktif"); err != nil {
		return err
	}

	// ── Area untuk tiap warehouse ──
	areaNames := []string{"Loading Dock", "Rak", "Lorong", "Toilet", "Area Sampah", "Kantor"}
	areaKategori := []string{"Dock", "Penyimpanan", "Jalur", "Fasilitas", "Limbah", "Fasilitas"}
	whRows, err := queryAll(`select id::text as id, nama from kebersihan_warehouse order by id`)
	if err != nil {
		return err
	}
	areaIDs := map[string]map[string]string{}
	for _, w := range whRows {
		wid := str(w["id"])
		areaIDs[wid] = map[string]string{}
		for i, name := range areaNames {
			var aid string
			if err := db.QueryRow(`insert into kebersihan_area ("warehouseId","nama","kategori","urutan","status","createdAt")
				values ($1,$2,$3,$4,$5, now()::text) returning id::text`,
				wid, name, areaKategori[i], fmt.Sprintf("%d", i+1), "Aktif").Scan(&aid); err != nil {
				return err
			}
			areaIDs[wid][name] = aid
		}
	}

	// ── Item ceklist kebersihan & maintenance ──
	kebersihanItems := []string{
		"Lantai bersih dan kering",
		"Rak bersih dan tertata",
		"Lorong dan jalur evakuasi aman",
		"Loading dock bersih",
		"Toilet bersih dan air lancar",
		"Tempat sampah tidak penuh",
		"Tidak ada tanda hama",
	}
	for i, name := range kebersihanItems {
		if _, err := db.Exec(`insert into kebersihan_ceklist_item ("jenis","nama","urutan","aktif","createdAt")
			values ($1,$2,$3,$4, now()::text)`, "Kebersihan", name, fmt.Sprintf("%d", i+1), "1"); err != nil {
			return err
		}
	}
	maintenanceItems := []string{
		"Listrik dan lampu",
		"Atap dan dinding",
		"Lantai",
		"Rak",
		"Pintu dan dock",
		"Forklift dan hand pallet",
		"APAR",
	}
	for i, name := range maintenanceItems {
		if _, err := db.Exec(`insert into kebersihan_ceklist_item ("jenis","nama","urutan","aktif","createdAt")
			values ($1,$2,$3,$4, now()::text)`, "Maintenance", name, fmt.Sprintf("%d", i+1), "1"); err != nil {
			return err
		}
	}

	// ── Contoh aset ──
	aset := []struct{ nama, kode, kategori, lokasi string }{
		{"Forklift Toyota 2.5T", "AST-FLK-001", "Forklift", "Loading Dock"},
		{"Hand Pallet 2T", "AST-HPT-001", "Hand Pallet", "Rak"},
		{"APAR 6 Kg", "AST-APR-001", "APAR", "Lorong"},
		{"Rak Besi A1", "AST-RAK-001", "Rak", "Rak"},
		{"AC Kantor 1 PK", "AST-AC-001", "Elektronik", "Kantor"},
	}
	for _, a := range aset {
		if _, err := db.Exec(`insert into kebersihan_aset ("warehouseId","areaId","nama","kode","kategori","lokasi","status","createdAt")
			values ($1,$2,$3,$4,$5,$6,$7, now()::text)`,
			whID, areaIDs[whID][a.lokasi], a.nama, a.kode, a.kategori, a.lokasi, "Aktif"); err != nil {
			return err
		}
	}

	// ── Contoh pengguna ──
	users := [][4]string{
		{"Budi Santoso", "Petugas", "0812-0000-0001", whID},
		{"Andi Pratama", "Teknisi", "0812-0000-0002", whID},
		{"Siti Rahma", "Supervisor", "0812-0000-0003", whID},
		{"Admin Gudang", "Admin", "0812-0000-0004", whID},
	}
	for _, u := range users {
		if _, err := db.Exec(`insert into kebersihan_user ("nama","peran","kontak","warehouseId","aktif","createdAt")
			values ($1,$2,$3,$4,'1', now()::text)`, u[0], u[1], u[2], u[3]); err != nil {
			return err
		}
	}

	// ── Foto contoh untuk data uji ──
	ensureSeedKebersihanFoto()
	const seedFotoJSON = `["/api/files/kebersihan/contoh-temuan.png"]`

	// ── Contoh laporan kebersihan (2 selesai + 1 dikirim) ──
	now := nowDateParts()
	makeCeklist := func(notOK []int) string {
		buf := "["
		for i, name := range kebersihanItems {
			status := "OK"
			catatan := ""
			for _, idx := range notOK {
				if idx == i {
					status = "Tidak OK"
					catatan = "Perlu perbaikan: " + name
				}
			}
			if i > 0 {
				buf += ","
			}
			foto := "[]"
			if status == "Tidak OK" {
				foto = seedFotoJSON
			}
			buf += fmt.Sprintf(`{"itemId":"%d","nama":%q,"status":"%s","catatan":%q,"foto":%s}`,
				i+1, name, status, catatan, foto)
		}
		return buf + "]"
	}
	reports := []struct {
		date                                   time.Time
		area, petugas, status, supervisor, jam string
		notOK                                  []int
	}{
		{now.AddDate(0, 0, -2), "Loading Dock", "Budi Santoso", "Selesai", "Siti Rahma", "08:15", []int{}},
		{now.AddDate(0, 0, -1), "Toilet", "Budi Santoso", "Selesai", "Siti Rahma", "08:20", []int{4}},
		{now, "Rak", "Budi Santoso", "Dikirim", "", "09:05", []int{1}},
	}
	for i, r := range reports {
		nomor := fmt.Sprintf("KRB-%s-%04d", r.date.Format("20060102"), i+1)
		if _, err := db.Exec(`insert into kebersihan_report
			("jenis","nomor","tanggal","jam","petugas","warehouseId","warehouseNama","areaId","areaNama",
			 "ceklistJson","catatan","fotoJson","status","skor","supervisor","catatanSupervisor","verifiedAt","createdAt")
			values ('Kebersihan',$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$16,$11,$12,$13,$14,$15, now()::text)`,
			nomor, r.date.Format("2006-01-02"), r.jam, r.petugas, whID, "Gudang Utama FCL",
			areaIDs[whID][r.area], r.area, makeCeklist(r.notOK),
			"Area sudah diperiksa sesuai ceklist harian.", r.status, scoreCeklist(r.notOK, len(kebersihanItems)),
			r.supervisor, catatanSupervisor(r.status),
			verifiedAtSeed(r.status, r.date), seedFotoJSON,
		); err != nil {
			return err
		}
	}

	// ── Contoh tiket maintenance ──
	type ticketSeed struct {
		nomor, area, judul, deskripsi, prioritas, status, teknisi, tindakan, biaya, selesai string
		offset                                                                              int
	}
	tickets := []ticketSeed{
		{"TKT-0001", "Toilet", "Keran toilet bocor", "Air keran toilet menetes dan lantai menjadi basah.", "Tinggi", "Ditugaskan", "Andi Pratama", "", "0", "", 0},
		{"TKT-0002", "Rak", "Rak besi penyok", "Rak besi A1 penyok pada tingkat kedua.", "Sedang", "Dikerjakan", "Andi Pratama", "", "0", "", 0},
		{"TKT-0003", "Loading Dock", "Lampu loading dock mati", "Lampu di area loading dock tidak menyala.", "Darurat", "Menunggu Verifikasi", "Andi Pratama", "Mengganti lampu LED 20W", "85000", "", 0},
		{"TKT-0004", "Kantor", "AC kurang dingin", "AC kantor perlu pembersihan filter.", "Rendah", "Selesai", "Andi Pratama", "Membersihkan filter dan isi freon", "150000", now.AddDate(0, 0, -1).Format("2006-01-02") + " 15:00", -2},
	}
	for i, t := range tickets {
		tgl := now.AddDate(0, 0, t.offset).Format("2006-01-02")
		target := now.AddDate(0, 0, 1).Format("2006-01-02")
		nomor := fmt.Sprintf("TKT-%s-%04d", strings.ReplaceAll(tgl, "-", ""), i+1)
		if _, err := db.Exec(`insert into kebersihan_tiket
			("nomor","tanggal","jam","pelapor","warehouseId","warehouseNama","areaId","areaNama","judul","deskripsi",
			 "prioritas","teknisi","target","jenis","jadwal","tindakan","sukuCadang","biaya","status",
			 "fotoSebelumJson","fotoSesudahJson","selesaiAt","dibuatOleh","createdAt")
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'Perbaikan','',$14,'',$15,$16,'["/api/files/kebersihan/contoh-temuan.png"]','["/api/files/kebersihan/contoh-temuan.png"]',$17,$18, now()::text)`,
			nomor, tgl, "09:30", "Budi Santoso", whID, "Gudang Utama FCL",
			areaIDs[whID][t.area], t.area, t.judul, t.deskripsi, t.prioritas, t.teknisi, target,
			t.tindakan, t.biaya, t.status, t.selesai, "Budi Santoso",
		); err != nil {
			return err
		}
	}

	// ── Contoh jadwal preventif ──
	preventif := []struct{ nama, area, jadwal, next, teknisi string }{
		{"Cek rutin forklift", "Loading Dock", "Mingguan", now.Format("2006-01-02"), "Andi Pratama"},
		{"Servis APAR bulanan", "Lorong", "Bulanan", now.AddDate(0, 0, 5).Format("2006-01-02"), "Andi Pratama"},
	}
	for _, p := range preventif {
		if _, err := db.Exec(`insert into kebersihan_preventif
			("nama","warehouseId","warehouseNama","areaId","areaNama","jadwal","tanggalMulai","tanggalBerikutnya","teknisi","keterangan","aktif","createdAt")
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'1', now()::text)`,
			p.nama, whID, "Gudang Utama FCL", areaIDs[whID][p.area], p.area, p.jadwal,
			now.Format("2006-01-02"), p.next, p.teknisi, "Pemeriksaan preventif rutin"); err != nil {
			return err
		}
	}
	return nil
}

func ensureSeedKebersihanFoto() {
	path := filepath.Join(kebersihanUploadDir(), "contoh-temuan.png")
	if _, err := os.Stat(path); err == nil {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, 320, 200))
	bg := color.RGBA{R: 226, G: 232, B: 240, A: 255}
	accent := color.RGBA{R: 37, G: 99, B: 235, A: 255}
	warn := color.RGBA{R: 249, G: 115, B: 22, A: 255}
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			c := bg
			if x < 8 || x >= 312 || y < 8 || y >= 192 {
				c = accent
			}
			if x >= 40 && x < 170 && y >= 60 && y < 140 {
				c = warn
			}
			if x >= 190 && x < 280 && y >= 80 && y < 120 {
				c = accent
			}
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	_ = png.Encode(f, img)
}

func nowDateParts() time.Time {
	return time.Now().Truncate(time.Hour * 24).Add(time.Hour * 12)
}

func nowUnixNano() int64 {
	return time.Now().UnixNano()
}

func catatanSupervisor(status string) string {
	if status == "Selesai" {
		return "Disetujui supervisor"
	}
	return ""
}

func verifiedAtSeed(status string, d time.Time) string {
	if status == "Selesai" {
		return d.Format("2006-01-02") + " 10:00"
	}
	return ""
}

// scoreCeklist menghitung skor 0..100 dari jumlah item OK dibagi item relevan
// (Tidak Berlaku tidak dihitung).
func scoreCeklist(notOK []int, total int) string {
	if total <= 0 {
		return "0"
	}
	bad := map[int]bool{}
	for _, idx := range notOK {
		bad[idx] = true
	}
	ok := total - len(bad)
	if ok < 0 {
		ok = 0
	}
	return fmt.Sprintf("%d", ok*100/total)
}

func kebersihanUploadDir() string {
	dir := strings.TrimSpace(os.Getenv("KEBERSIHAN_UPLOAD_DIR"))
	if dir == "" {
		dir = "/app/uploads/kebersihan"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fallback := "./uploads/kebersihan"
		_ = os.MkdirAll(fallback, 0o755)
		return fallback
	}
	return dir
}

func handleKebersihanFileDownload(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/files/kebersihan/")
	if name == "" || !safeFileName.MatchString(name) || strings.Contains(name, "..") {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	path := filepath.Join(kebersihanUploadDir(), name)
	data, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	ext := strings.ToLower(filepath.Ext(name))
	ct := map[string]string{
		".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
		".webp": "image/webp", ".gif": "image/gif",
	}[ext]
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

// saveKebersihanUpload menyimpan file foto kebersihan/maintenance secara lokal.
func saveKebersihanUpload(data []byte, ext string) (string, error) {
	dir := kebersihanUploadDir()
	name := fmt.Sprintf("%d-%d%s", nowUnixNano(), len(data)%100000, ext)
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		return "", err
	}
	return "/api/files/kebersihan/" + name, nil
}
