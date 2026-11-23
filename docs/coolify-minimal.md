# Deploy GhostWMS di Coolify — Mode Minimal (2 Container)

Panduan ini deploying GhostWMS dengan **hanya 2 container yang running**:

| # | Container | Isi |
|:--|:--|:--|
| 1 | **website** | nginx (frontend admin) + `core-service` + `admin-service` (Go) + Redis + etcd + MinIO, semua dalam **satu image** yang dijalankan oleh `supervisord` |
| 2 | **postgres** | PostgreSQL 17 |

Berbeda dengan [`coolify.md`](./coolify.md) yang menjalankan 9 container, mode ini menggabung seluruh backend + infra pendukung ke satu container `website`, sehingga di Coolify hanya ada 2 service.

> Cocok untuk server kecil / demo / produksi ringan. Trade-off: semua proses berbagi satu container, jadi restart `website` me-restart semuanya, dan scaling horizontal tidak bisa memisah backend dari frontend.

---

## File yang dipakai

| File | Fungsi |
|:--|:--|
| [`deploy/coolify/Dockerfile`](../deploy/coolify/Dockerfile) | Image all-in-one `website` (multi-stage: frontend + Go + etcd + MinIO) |
| [`deploy/coolify/nginx.conf`](../deploy/coolify/nginx.conf) | nginx → proxy ke backend di `127.0.0.1` (satu container) |
| [`deploy/coolify/supervisord.conf`](../deploy/coolify/supervisord.conf) | Menjalankan etcd, redis, minio, core, admin, nginx |
| [`deploy/coolify/entrypoint.sh`](../deploy/coolify/entrypoint.sh) | Render config dari env + tunggu PostgreSQL |
| [`deploy/coolify/wait-for.sh`](../deploy/coolify/wait-for.sh) | Helper tunggu TCP port siap |
| [`docker-compose.coolify.yaml`](../docker-compose.coolify.yaml) | Compose 2 service: `website` + `postgres` |

---

## 1. Prasyarat

- Coolify v4 sudah jalan di server.
- DNS A record untuk domain frontend, mis. `wms.domainanda.com` → IP server.
- Repo `whymikdad/WHS-FCL` sudah terhubung ke Coolify (GitHub App / GitLab token / deploy key).
- Resource: minimal **2 vCPU / 4 GB RAM** disarankan (build Go + pnpm cukup berat; build pertama bisa 5–15 menit).

---

## 2. Buat resource di Coolify

### Opsi A — Docker Compose (paling simpel, dijamin tepat 2 container) ✅

1. **New Project → New Resource → Docker Compose**
2. **Source**: repo `whymikdad/WHS-FCL`, branch `main`
3. **Docker Compose Location**: `docker-compose.coolify.yaml`
4. Coolify akan mem-build image `website` dari `deploy/coolify/Dockerfile` dan menarik `postgres:17-alpine`.
5. Isi **Environment Variables** (lihat §3), lalu **Deploy**.

Hasil: 2 service (`website`, `postgres`) dalam satu resource Docker Compose.

### Opsi B — 2 resource terpisah (Application + Database)

Kalau Anda ingin tampilan Coolify berupa **2 resource terpisah** (satu "Application", satu "Database"):

1. **New Resource → Database → PostgreSQL** (versi 17). Catat nama host internalnya
   (Coolify menampilkan connection string, host-nya berupa nama container, mis. `postgresql-xxxx`).
2. **New Resource → Application → Public Repository** (atau sumber Git Anda):
   - **Build Pack**: Dockerfile
   - **Base Directory**: `/` (root repo)
   - **Dockerfile Location**: `deploy/coolify/Dockerfile`
   - **Port**: `8080`
3. Di Application, set environment `DB_HOST` = host internal PostgreSQL dari langkah 1
   (dan `DB_PORT=5432`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` sesuai database yang dibuat).
4. Pastikan Application dan Database berada di **network Coolify yang sama** agar bisa saling akses.
5. **Deploy**.

> Opsi A lebih anti-gagal karena networking antar-container dijamin oleh compose. Opsi B memberi pemisahan resource yang lebih rapi di UI Coolify.

---

## 3. Environment Variables

> ✅ **Mode otomatis:** nilai secret sudah ditanam sebagai default di `docker-compose.coolify.yaml`, jadi saat deploy Coolify langsung memakainya **tanpa perlu input manual**. Tabel di bawah untuk referensi / jika ingin mengganti. (Catatan: repo ini public, sehingga secret default ikut terbaca — ganti bila perlu.)

Set di tab **Environment** Coolify (level resource/project, bukan per-service).

| Variable | Default | Keterangan |
|:--|:--|:--|
| `POSTGRES_PASSWORD` | `*Abcd123456` | Password PostgreSQL. Dipakai `postgres` & `website` |
| `REDIS_PASSWORD` | `*Abcd123456` | Password Redis (internal container) |
| `MINIO_ROOT_PASSWORD` | `*Abcd123456` | Password MinIO (internal container) |
| `JWT_SIGNING_KEY` | `dev_only_change_me_in_prod` | **Wajib diganti di produksi** — kunci tanda tangan JWT |
| `AES_KEY` | `f51d66a73d8a0927` | **Wajib diganti di produksi** — 16/24/32 byte. Otomatis dipakai juga sebagai `VITE_AES_KEY` saat build frontend |
| `APP_VERSION` | `1.0.0` | Tag image hasil build |
| `PORT` | `8082` | Port host untuk frontend (Opsi A) |
| `FCL_WEBHOOK_PORT` | `8085` | Port host webhook/ADMS mesin fingerprint |

Opsional (sudah benar untuk mode minimal): `DB_HOST=postgres`, `DB_PORT=5432`, `DB_USER=postgres`, `DB_NAME=ghost_wms`.

> ⚠️ **Penting soal `AES_KEY`**: frontend mengenkripsi password login dengan `VITE_AES_KEY` yang ditanam saat build. Compose ini otomatis menyamakan `VITE_AES_KEY` dengan `AES_KEY`. Jika Anda mengubah `AES_KEY`, **Redeploy** supaya frontend ter-build ulang dengan kunci yang sama — kalau tidak, login gagal.

> ⚠️ Ubah password/kunci **sekali di Environment Coolify**, lalu **Redeploy**. Jangan mengubah hanya di satu service.

---

## 4. Domain & Port

Tambahkan domain **hanya untuk `website`**, arahkan ke **port container `8080`**:

| Service | Container Port | Domain contoh |
|:--|:--|:--|
| `website` | `8080` | `https://wms.domainanda.com` |

nginx di dalam `website` sudah mem-proxy semua path yang dibutuhkan, jadi **tidak perlu subdomain API terpisah**:

- `/admin/*` → admin-service REST (`127.0.0.1:6900`)
- `/events` → SSE notifikasi (`127.0.0.1:6901`)
- `/api/*` → FCL API (`127.0.0.1:6905`)
- `/api/warehouse3d/activity/stream` → SSE Warehouse 3D
- `/iclock/`, `/fp` → webhook fingerprint (port 80 internal)
- `/oss/` → MinIO (opsional, untuk upload/download file dari browser)

Karena frontend memanggil API secara relatif (`VITE_GLOB_API_URL=/`), semuanya **same-origin** — tidak perlu mengubah CORS.

### Mesin fingerprint (opsional)

Mesin Solution X900 hanya mendukung HTTP. Webhook dipublish ke host port **8085**:
`http://<IP-SERVER>:8085/iclock/cdata?SN=<serial>` dan `http://<IP-SERVER>:8085/fp`.
Pastikan firewall mengizinkan TCP 8085 dari jaringan mesin.

### Upload file MinIO (opsional)

Agar browser bisa upload/download file tanpa subdomain MinIO, set:
```
MINIO_UPLOAD_HOST=wms.domainanda.com/oss
MINIO_DOWNLOAD_HOST=http://wms.domainanda.com/oss
```
nginx meneruskan `/oss/` ke MinIO internal. (URL presigned MinIO memakai skema `http`; jika situs Anda HTTPS penuh dan butuh upload file, pertimbangkan subdomain MinIO terpisah seperti di `coolify.md`.)

---

## 5. Deploy & inisialisasi database

1. Pastikan Environment (§3) sudah diisi, lalu klik **Deploy**. Build pertama memakan waktu.
2. **Migration DB jalan otomatis** saat `core-service` start (`migrate: true`). Tidak perlu SQL manual.
3. Saat tabel `sys_users` masih kosong, `core-service` otomatis membuat super admin **`admin` / `admin`**. **Segera ganti password** setelah login.
4. (Opsional) Data demo: set `WMS_DEMO_SEED=true` — jangan dipakai di produksi.

---

## 6. Verifikasi setelah deploy

- Frontend: `https://wms.domainanda.com` terbuka, halaman login tampil.
- Login `admin` / `admin` berhasil (jika gagal `db error`, lihat §7).
- Di Coolify tab **Logs** service `website`, cari:
  - `core-service` → "service registered"
  - `admin-service` → "started"
- DevTools Network → `/events` terhubung (`text/event-stream`).

Cek cepat dari server (Opsi A):
```bash
docker compose -f docker-compose.coolify.yaml ps          # harus 2 service running
docker compose -f docker-compose.coolify.yaml logs website
```

---

## 7. Troubleshooting

| Gejala | Kemungkinan penyebab | Solusi |
|:--|:--|:--|
| Login gagal `db error` | Tabel belum ada / koneksi DB ditolak / password salah | Cek logs `website` (cari `failed creating schema resources` / `password authentication failed`). Pastikan `POSTGRES_PASSWORD` sama untuk `postgres` & `website`, lalu **Redeploy** |
| Login gagal setelah ganti `AES_KEY` | Frontend masih pakai `VITE_AES_KEY` lama | **Redeploy** (build ulang) supaya `VITE_AES_KEY` = `AES_KEY` baru |
| 502/504 ke `/admin` atau `/api` | core/admin belum start | Cek logs `website`; supervisord akan auto-restart. Pastikan etcd/redis/minio ikut hidup |
| `core-service` restart terus | Dependensi (etcd/redis/minio/postgres) belum siap | Normal sesaat saat start; `wait-for.sh` + `startretries` menangani. Jika terus-menerus, cek logs masing-masing proses |
| Build gagal tarik etcd/minio | Jaringan ke GitHub terbatas | etcd & MinIO diunduh dari GitHub release (bukan pull registry). Pastikan server bisa akses `github.com` |
| Upload file gagal | `MINIO_UPLOAD_HOST`/`DOWNLOAD_HOST` belum diset | Set sesuai §4 (opsional) |
| Password tidak cocok | Env diubah hanya di satu service | Set password sekali di Environment Coolify, lalu Redeploy |

---

## 8. Backup

Volume yang perlu dibackup: `pgdata` (PostgreSQL), `miniodata` (file), `etcddata` (registry).
Di Coolify: tab **Storages** → backup otomatis ke S3-compatible storage.

Manual (Opsi A):
```bash
docker compose -f docker-compose.coolify.yaml exec postgres \
  pg_dump -U postgres ghost_wms > backup.sql
```

---

## 9. Catatan keamanan

- Container `website` berjalan sebagai **root** di dalam container (diperlukan agar nginx + banyak proses + bind port 80 untuk webhook bisa jalan bersama). Ini trade-off dari mode all-in-one.
- **Wajib** ganti `JWT_SIGNING_KEY`, `AES_KEY`, dan semua password default sebelum produksi.
- Redis, etcd, MinIO hanya listen di `127.0.0.1` dalam container — tidak diekspos ke publik.
- Hanya port `8080` (frontend/API) dan `8085` (webhook, opsional) yang dipublish ke host.