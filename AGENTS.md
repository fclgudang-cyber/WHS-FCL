# FCL Warehouse (GhostWMS fork)

Sub-project rules: `backend/AGENTS.md` and `frontend/admin/AGENTS.md` are authoritative for their layers. Read those before editing Go or Vue. Root README describes upstream GhostWMS and is stale for mobile (it says Flutter; the real PDA client is `android-pda`).

## Layout
- `backend/app/{admin,app,core}/service`: 3 Kratos services. admin/app are BFFs; core owns ent/DB.
- `backend/api/protos` (source) → `backend/api/gen/go` + `frontend/admin/apps/admin/src/api/generated/admin/service/v1/index.ts` (generated, never hand-edit).
- `frontend/admin`: Vben admin UI. FCL-specific pages live under `src/views/app`; shared FCL table API in `src/api/warehouse`.
- `android-pda`: native Kotlin + Compose handheld app (separate Gradle build, not part of pnpm/Go).
- `docker-compose.yaml` = full local stack; `docker-compose.coolify.yaml` = minimal deploy (postgres + website only).

## Backend commands (from `backend/`)
- `make api` proto → Go; `make openapi`; `make gen` = ent + api + openapi; `make build`; `make test` (`go test ./...`).
- `make plugin` installs protoc plugins required by `make api` (buf + go/kratos/wind-toolkit plugins). Without them `buf generate` fails with "protoc-gen-* not found".
- Exception to "never hand-edit generated code": `backend/app/admin/service/internal/server/i_file_transfer_http.pb.go` is hand-patched to set the `UploadFileRequest.Source` oneof for multipart uploads (POST + PUT). Re-apply this patch after `make api` regenerates it; otherwise System → File Management upload fails with `unknown upload source`.
- Admin TS types come from a different template: `buf generate --template buf.admin.typescript.gen.yaml` in `backend/api`.
- **Ent regeneration must use feature flags** (see `backend/app.mk`): `privacy`, `entql`, `sql/modifier`, `sql/upsert`, `sql/lock`. Plain `ent generate ./ent/schema` deletes `ent/privacy` and breaks the build.
- If codegen runs through a root-owned Docker container, generated files become root-owned; `git checkout`/`reset` will fail until ownership is restored (`docker run --rm -v "$PWD":/src alpine chown -R 1000:1000 /src/backend/api/gen`).

## FCL-specific backend exception
- `backend/app/admin/service/internal/{db.go,tables.go,adms.go,webhook.go,server.go}` **do talk to the DB directly** via `db.Exec` and expose a generic REST table API `/api/tables/{table}`. This intentionally violates the "admin BFF never touches DB" rule in `backend/AGENTS.md` — do not "fix" it.
- `NewAuthorizer()` returns `noop.State{}` (backend/app/admin/service/internal/data/data.go): server-side authz is effectively disabled. Route `meta.authority` in the frontend does not enforce anything.
- Frontend fine-grained gates use `v-access="'<code>'"`, with codes populated by `loadMyPermissions()` in `frontend/admin/apps/admin/src/stores/authentication.store.ts` (role codes from `/admin/v1/perm-codes` + `position.permissions`). `v-auth` is not registered in this app.
- Tables created only by the generic API are auto-created with `id bigserial` + `"createdAt" text`; add other columns via `ALTER TABLE ... ADD COLUMN IF NOT EXISTS` in `Init()` (`server.go`).

## Frontend commands (from `frontend/admin/`)
- `pnpm install`, `pnpm dev`, `pnpm build`, `pnpm check` (circular → dep → type → cspell), `pnpm test:unit`, `pnpm lint` / `pnpm format`.
- `pnpm check:type` is the cheapest way to catch generated-type drift after proto changes.

## Hak akses (Position → "Hak Akses")
- Master list kode fitur: `frontend/admin/apps/admin/src/constants/permissions.ts` (grup + label + kode). Tambah fitur baru di sini, lalu pakai kodenya di `meta.authority` dan `v-access`.
- Picker: `src/adapter/component/PermissionCheckboxGroup` (nama form: `PermissionCheckboxGroup`), dipakai di `views/app/opm/position/position-drawer.vue`.
- Kode efektif: `loadMyPermissions()` di `src/stores/authentication.store.ts`. Tanpa Position **atau** Position tanpa hak akses → kode role (kompatibel); Position berisi hak akses → kode Position saja (strict) + `sys:access_backend`.
- Filter menu/route: `src/router/access.ts` (`filterAccessRoutes`), redirect ke menu pertama yang boleh diakses atau `/403` di `src/router/guard.ts`.
- Pertahankan `sys:platform_admin` / `sys:tenant_manager` di `meta.authority` route FCL agar akun tanpa Position (admin) tidak kehilangan menu.
- Komponen VbenForm kustom yang memakai checkbox sendiri **wajib** mendeklarasikan `change` di `defineEmits` (lihat `PermissionCheckboxGroup.vue`). Kalau tidak, listener `onChange` bawaan form jatuh ke root element dan menerima event DOM yang bubble dari checkbox (nilai `"on"`), sehingga pilihan tidak tersimpan.
- Regresi picker diuji via `pnpm test:unit` (`src/adapter/component/PermissionCheckboxGroup/__tests__`); `vitest.config.ts` root memetakan alias `#/`.
- Position sebuah akun diatur di Users → Edit → Position (`positionIds`). Field form yang `disabled` **tetap divalidasi** vee-validate; atur aturan wajib lewat `dependencies.rules` (contoh password di `user-drawer`, lihat `user-form-schema.ts`), jangan `rules` statis, kalau tidak penyimpanan edit selalu gagal tanpa pesan.
- `UserService.List` (core) meng-enrich `positionNames`/`roleNames`; `Get` sudah melakukannya. Tanpa ini kolom Position di tabel Users selalu kosong walau assignment tersimpan.

## Deploy / runtime
- No GitLab CI (the build job was removed; `.gitlab-ci.yml` absent). Both `origin` (GitLab `whymikdad/WHS-FCL`) and `github` (`fclgudang-cyber/WHS-FCL`) remotes exist; `main` is the deployed branch.
- Coolify uses `docker-compose.coolify.yaml` + `deploy/coolify/Dockerfile`. Build-time `VITE_AES_KEY` must equal runtime `aes_key` (same default in both places). Copy `.env.example` → `.env` and set JWT/DB/MinIO secrets.
- Docker Hub pull/build TLS error `x509: certificate is valid for *.ticketbooth.com.au ... not registry-1.docker.io` means the deploy server's dnsmasq has a stale `address=/registry-1.docker.io/<old-ip>` pin (was in `/etc/dnsmasq.d/dockerhub.conf`, added 2025-11). Remove the pin/local entries and restart dnsmasq; it must forward to dnscrypt-proxy `127.0.0.1#5353`. Also remove `*.old`/`*.bak` files from `/etc/dnsmasq.d` since dnsmasq still loads them.
- FCL webhook/ADMS port `8085`; uploads are a named volume `fcl-uploads`; WhatsApp gateway config lives in table `wa_gateway` (shared by all browsers).

## Android PDA build (from `android-pda/`)
- Gradle wrapper is executable; use `./gradlew --no-daemon assembleDebug|assembleRelease`. JDK 17+ required (this machine: `/home/mikdad/tools/jdk-21.0.12.1+1`, SDK at `/home/mikdad/Android/Sdk`; neither `java` nor `go` is on PATH by default).
- `minSdk = 21` (Android 5+). Release APK is signed only if `android-pda/keystore.properties` + `fcl-release.jks` exist (both gitignored); otherwise output is `app-release-unsigned.apk`.
- Android 5/6 lacks Let's Encrypt roots: `ApiClient` installs a composite OkHttp `X509TrustManager` using bundled ISRG X1/X2 PEMs. `network_security_config.xml` alone does not work below API 24.
- Built APKs are copied to `/home/mikdad/Documents/Aplikasi PDA/`.

## Verification before pushing
- Go: `cd backend && go test ./...` (or `make test`), plus `go build ./app/...` after proto/ent regen.
- Vue: `cd frontend/admin && pnpm check:type`.
- Android: `cd android-pda && ./gradlew --no-daemon assembleRelease`.
