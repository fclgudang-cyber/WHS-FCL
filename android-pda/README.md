# FCL Warehouse — PDA (Android Native)

Aplikasi handheld/PDO untuk FCL Warehouse. **100% native Android (Kotlin + Jetpack Compose)** — tanpa WebView, tanpa Capacitor/Cordova.

Fitur mengikuti Mode PDA pada web admin:

| Menu | Fungsi |
| --- | --- |
| **Beranda** | Profil tersinkron ke master karyawan (otomatis atau pilih manual), shift/roster, jam masuk–pulang |
| **Asset SO** | Daftar tugas stock opname aset, scan kode aset, progres, undo scan, selesaikan / reset sesi |
| **Cek Stock** | Cari berdasarkan lokasi / SKU / barcode, ringkasan stok, status rendah & mendekati expired, rincian batch |
| **Stock Opname** | Buat sesi per lokasi / semua lokasi, hitung fisik per barang, selesaikan, adjustment, tolak, hapus |
| **Petty Cash** | Tambah periode, tambah/edit transaksi masuk–keluar, tandai lunas, upload bukti transfer (tersinkron tabel `pettycashperiod`, `pettycash`, `pettycashkategori` di web) |

## Cara pakai

1. Pasang APK di perangkat Android (**min. Android 5.0 / API 21**, `minSdk = 21`).
2. Buka aplikasi — alamat server sudah terisi otomatis (`https://it.fcl-whs.web.id`).
3. Masuk dengan username & password akun admin FCL.
4. Gunakan scanner bawaan (mode keyboard wedge + Enter) atau ketik manual.

Alamat server bawaan bisa diganti saat build dengan `-PfclServer=...`, dan masih dapat diubah lewat ikon ⚙ di kanan atas (sesi akan diminta login ulang).

## Build

Prasyarat: JDK 17, Android SDK (platform 35, build-tools 35.0.0).

```bash
cd android-pda
# opsional: isi alamat server default saat build
./gradlew --no-daemon assembleDebug -PfclServer=https://it.fcl-whs.web.id
```

Hasil: `app/build/outputs/apk/debug/app-debug.apk`

Release (butuh `keystore.properties` di folder `android-pda/`):

```properties
storeFile=fcl-release.jks
storePassword=...
keyAlias=fcl
keyPassword=...
```

```bash
./gradlew --no-daemon assembleRelease
```

Tanpa `keystore.properties`, hasilnya `app-release-unsigned.apk`.

Atau dari Android Studio: **Open** folder `android-pda` → **Build → Build Bundle(s)/APK(s) → Build APK(s)**.

## Arsitektur

```
app/src/main/java/com/fcl/warehouse/
├── MainActivity.kt          # entry point Compose
├── FclApp.kt                # Application + container (store/api/repo)
├── data/
│   ├── ApiClient.kt         # REST FCL: /admin/v1/*, /api/tables/{t}
│   ├── SessionStore.kt      # sesi + alamat server (SharedPreferences)
│   ├── Models.kt            # model + parser JSON + helper stok/shift
│   ├── PettyCash.kt         # model periode/transaksi/kategori + helper rupiah
│   ├── Repo.kt              # query tabel
│   └── Json.kt              # helper JSON
├── ui/
│   ├── AppRoot.kt           # login, top bar, navigasi, pengaturan
│   ├── theme/Theme.kt       # warna & tipografi PDA
│   ├── components/          # kartu, badge, chip, scan field, dialog
│   ├── home/                # Beranda
│   ├── asset/               # Asset Stock Opname
│   ├── stock/               # Cek Stock
│   ├── opname/              # Stock Opname
│   └── pettycash/           # Petty Cash (periode, transaksi, bukti transfer)
└── util/Feedback.kt         # bunyi + getar saat scan
```

Kontrak backend sama dengan web:

- `POST /admin/v1/login` — password dienkripsi AES-CBC/PKCS7 (key = IV = `f51d66a73d8a0927`), Base64.
- `GET /admin/v1/me` — profil pengguna.
- `GET|POST|PATCH|DELETE /api/tables/{tabel}` — filter `f_<kolom>`, `Authorization: Bearer <token>`.
- `POST /api/file/upload` — multipart `file` + `period` untuk bukti transfer Petty Cash (maks. 12 MB).

Token di-refresh otomatis saat menerima `401`.
