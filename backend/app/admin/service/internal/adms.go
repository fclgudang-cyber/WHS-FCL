// adms.go — auto-registrasi mesin fingerprint yang terhubung via protokol ADMS.
// Mesin ZKTeco/ADMS biasanya memanggil GET/POST /iclock/cdata?SN=<serial>.
// SN + IP request disimpan ke fcl_api_devices agar muncul di "Daftar Mesin Fingerprint".
package fcl

import (
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func registerADMSDevice(sn, ip string) {
	sn = strings.TrimSpace(sn)
	if sn == "" {
		return
	}
	var id string
	err := db.QueryRow(`select id from fcl_api_devices where lower(serialnumber) = lower($1) limit 1`, sn).Scan(&id)
	if err == nil && id != "" {
		// Perbarui IP bila berubah
		_, _ = db.Exec(`update fcl_api_devices set ipaddress = $1 where id = $2`, ip, id)
		return
	}
	_, _ = db.Exec(`insert into fcl_api_devices
		(id, nama, merk, ipaddress, serialnumber, aktif, keterangan, "createdAt")
		values ($1,$2,$3,$4,$5,$6,$7,$8)`,
		"adms-"+strings.ToLower(sn), "ADMS "+sn, "Solution X900", ip, sn, "Ya",
		"Auto-terdaftar via ADMS", time.Now().Format(time.RFC3339))
}

func handleADMS(w http.ResponseWriter, r *http.Request) {
	sn := r.URL.Query().Get("SN")
	if sn == "" {
		sn = r.URL.Query().Get("sn")
	}
	ip := clientIP(r)
	body, _ := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if sn == "" && (r.Method == http.MethodPost || r.Method == http.MethodPut) {
		if values, err := url.ParseQuery(string(body)); err == nil {
			sn = values.Get("SN")
			if sn == "" {
				sn = values.Get("sn")
			}
		}
	}
	// Raw log membantu memastikan apakah mesin benar-benar mengirim data ke server ini.
	_, _ = db.Exec(`insert into fcl_adms_log (method, query, body, ip, "createdAt") values ($1,$2,$3,$4,$5)`,
		r.Method, r.URL.RawQuery, string(body), ip, time.Now().Format(time.RFC3339))
	registerADMSDevice(sn, ip)

	// ADMS ATTLOG: satu baris = "userID<TAB>YYYY-MM-DD HH:MM:SS<TAB>verify<TAB>inOut".
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		records := parseADMSAttlog(string(body))
		if len(records) > 0 {
			ingestFingerprintRecords(records)
		}
	}

	w.Header().Set("Content-Type", "text/plain")
	_, _ = w.Write([]byte("OK\n"))
}

func parseADMSAttlog(body string) []map[string]any {
	out := []map[string]any{}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		tanggal, jam, status := "", "", ""
		if len(parts) >= 5 && len(parts[1]) == 10 {
			// Format ZKTeco: "userID  YYYY-MM-DD  HH:MM:SS  verify  inOut ..."
			tanggal = parts[1]
			jam = parts[2]
			status = parts[4]
		} else {
			ts := strings.ReplaceAll(parts[1], "T", " ")
			if len(ts) < 16 {
				continue
			}
			tanggal = ts[:10]
			jam = ts[11:19]
			if len(parts) >= 4 {
				status = parts[3]
			}
		}
		if len(jam) > 8 {
			jam = jam[:8]
		}
		tipe := "IN"
		if strings.TrimSpace(status) != "" && strings.TrimSpace(status) != "0" {
			tipe = "OUT"
		}
		out = append(out, map[string]any{
			"fingerprintId": parts[0],
			"karyawanId":    parts[0],
			"nama":          parts[0],
			"tanggal":       tanggal,
			"jam":           jam,
			"tipe":          tipe,
		})
	}
	return out
}
