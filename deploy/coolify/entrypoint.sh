#!/bin/sh
# =====================================================================
# Entrypoint image all-in-one GhostWMS (deploy/coolify).
# 1. Render placeholder ${VAR:default} di config core & admin dari env.
# 2. Patch URI asynq (di server.yaml hardcoded) agar pakai Redis lokal.
# 3. Siapkan env untuk etcd / redis / minio / FCL.
# 4. Tunggu PostgreSQL, lalu jalankan supervisord.
# =====================================================================
set -eu

# ---------- default khusus all-in-one (infra di 127.0.0.1) ----------
: "${DB_HOST:=postgres}"
: "${DB_PORT:=5432}"
: "${DB_USER:=postgres}"
: "${DB_PASSWORD:=*Abcd123456}"
: "${DB_NAME:=ghost_wms}"
: "${REDIS_PASSWORD:=*Abcd123456}"
: "${REDIS_ADDR:=127.0.0.1:6379}"
: "${ETCD_ENDPOINT:=127.0.0.1:2379}"
: "${MINIO_ENDPOINT:=127.0.0.1:9000}"
: "${MINIO_ACCESS_KEY:=root}"
: "${MINIO_SECRET_KEY:=$REDIS_PASSWORD}"
: "${MINIO_UPLOAD_HOST:=127.0.0.1:9000}"
: "${MINIO_DOWNLOAD_HOST:=http://127.0.0.1:9000}"
: "${TRACE_ENDPOINT:=127.0.0.1:4317}"
: "${jwt_signing_key:=dev_only_change_me_in_prod}"
: "${aes_key:=f51d66a73d8a0927}"
export DB_HOST DB_PORT DB_USER DB_PASSWORD DB_NAME \
       REDIS_PASSWORD REDIS_ADDR ETCD_ENDPOINT \
       MINIO_ENDPOINT MINIO_ACCESS_KEY MINIO_SECRET_KEY \
       MINIO_UPLOAD_HOST MINIO_DOWNLOAD_HOST TRACE_ENDPOINT \
       jwt_signing_key aes_key

# ---------- helper render (pola backend/deploy/entrypoint.sh) ----------
escape() { printf '%s' "$1" | sed -e 's/[\\&|]/\\&/g'; }

render_var() {
  dir=$1; name=$2; default=$3
  eval "value=\${$name-}"
  [ -n "$value" ] || value=$default
  escaped=$(escape "$value")
  a='\$'; b='{'
  pattern="$a$b$name:[^}]*}"
  for f in "$dir"/*.yaml; do
    [ -f "$f" ] || continue
    sed -i "s|$pattern|$escaped|g" "$f"
  done
}

render_dir() {
  dir=$1
  render_var "$dir" DB_HOST postgres
  render_var "$dir" DB_PORT 5432
  render_var "$dir" DB_USER postgres
  render_var "$dir" DB_PASSWORD '*Abcd123456'
  render_var "$dir" DB_NAME ghost_wms
  render_var "$dir" REDIS_ADDR 127.0.0.1:6379
  render_var "$dir" REDIS_PASSWORD '*Abcd123456'
  render_var "$dir" ETCD_ENDPOINT 127.0.0.1:2379
  render_var "$dir" MINIO_ENDPOINT 127.0.0.1:9000
  render_var "$dir" MINIO_ACCESS_KEY root
  render_var "$dir" MINIO_SECRET_KEY '*Abcd123456'
  render_var "$dir" MINIO_UPLOAD_HOST 127.0.0.1:9000
  render_var "$dir" MINIO_DOWNLOAD_HOST http://127.0.0.1:9000
  render_var "$dir" TRACE_ENDPOINT 127.0.0.1:4317
  render_var "$dir" jwt_signing_key dev_only_change_me_in_prod
  render_var "$dir" aes_key f51d66a73d8a0927

  # server.yaml menanam URI asynq secara hardcoded (redis://:pass@redis:6379/1).
  # Ganti agar menunjuk Redis lokal + password dari env.
  if [ -f "$dir/server.yaml" ] && grep -q 'uri: "redis://' "$dir/server.yaml"; then
    pw=$(escape "$REDIS_PASSWORD")
    sed -i "s|uri: \"redis://[^\"]*\"|uri: \"redis://:${pw}@127.0.0.1:6379/1\"|g" "$dir/server.yaml"
  fi
}

render_dir /opt/ghost/core/configs
render_dir /opt/ghost/admin/configs

# ---------- env untuk proses internal ----------
# etcd single-node, hanya listen di loopback.
export ETCD_NAME=default
export ETCD_DATA_DIR=/var/lib/etcd
export ETCD_LISTEN_CLIENT_URLS=http://127.0.0.1:2379
export ETCD_ADVERTISE_CLIENT_URLS=http://127.0.0.1:2379
export ETCD_LISTEN_PEER_URLS=http://127.0.0.1:2380
export ETCD_INITIAL_ADVERTISE_PEER_URLS=http://127.0.0.1:2380
export ETCD_INITIAL_CLUSTER=default=http://127.0.0.1:2380
export ETCD_INITIAL_CLUSTER_TOKEN=ghost-etcd
export ETCD_INITIAL_CLUSTER_STATE=new
export ETCDCTL_API=3

# MinIO
export MINIO_ROOT_USER="$MINIO_ACCESS_KEY"
export MINIO_ROOT_PASSWORD="$MINIO_SECRET_KEY"

# FCL (di dalam admin-service) — auth pakai JWT utama.
export DATABASE_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable"
export JWT_SIGNING_KEY="$jwt_signing_key"
export FCL_ADDR="${FCL_ADDR:-:6905}"
export FCL_WEBHOOK_ADDR="${FCL_WEBHOOK_ADDR:-:80}"

mkdir -p /app/uploads /var/lib/etcd /var/lib/redis /var/lib/minio /run/nginx

# ---------- tunggu PostgreSQL sebelum supervisord ----------
echo "[entrypoint] menunggu PostgreSQL ${DB_HOST}:${DB_PORT} ..."
/opt/ghost/wait-for.sh "${DB_HOST}:${DB_PORT}"

echo "[entrypoint] menjalankan supervisord (nginx + core + admin + redis + etcd + minio)"
exec "$@"