# =====================================================================
# GhostWMS — image "website" ALL-IN-ONE untuk Coolify (deploy minimal)
# ---------------------------------------------------------------------
# Satu container berisi:
#   nginx (frontend admin)  + core-service + admin-service (Go)
#   + Redis + etcd + MinIO  (dijalankan oleh supervisord)
#
# Dipasangkan dengan PostgreSQL terpisah => total HANYA 2 container.
#
# Build context = ROOT repo (bukan folder ini):
#   docker build -f deploy/coolify/Dockerfile -t ghost-wms/website .
# =====================================================================

# ARG yang dipakai di FROM harus dideklarasikan sebelum FROM pertama.
ARG GO_VERSION=1.26.4

# ---------------------------------------------------------------------
# Stage 1 — build frontend admin (Vue 3 / Vben)
# ---------------------------------------------------------------------
FROM node:20-slim AS web-builder

ENV PNPM_HOME="/pnpm"
ENV PATH="$PNPM_HOME:$PATH"
ENV NODE_OPTIONS=--max-old-space-size=8192
ENV TZ=Asia/Shanghai

RUN corepack enable

WORKDIR /app
COPY frontend/admin/ /app/

# VITE_AES_KEY harus SAMA dengan aes_key backend (enkripsi password login).
ARG VITE_AES_KEY=f51d66a73d8a0927
ARG VITE_GLOB_API_URL=
ARG VITE_GLOB_SSE_URL=

RUN pnpm install --frozen-lockfile
RUN if [ -n "$VITE_GLOB_API_URL" ]; then export VITE_GLOB_API_URL; fi && \
    if [ -n "$VITE_GLOB_SSE_URL" ]; then export VITE_GLOB_SSE_URL; fi && \
    export VITE_AES_KEY="$VITE_AES_KEY" && \
    pnpm run build --filter=@vben/web-antd

# ---------------------------------------------------------------------
# Stage 2 — build backend Go (core-service + admin-service)
# ---------------------------------------------------------------------
FROM golang:${GO_VERSION}-alpine AS go-builder

ARG APP_VERSION=1.0.0
ARG GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct

WORKDIR /src
COPY backend/ /src/

RUN GOPROXY=${GOPROXY} GOSUMDB=off go mod download

# Build dua service sekaligus supaya cache modul dipakai bersama.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags "-X main.version=$APP_VERSION" \
    -o /out/core/server ./app/core/service/cmd/server/ && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags "-X main.version=$APP_VERSION" \
    -o /out/admin/server ./app/admin/service/cmd/server/

# Tanamkan config ke image (pola sama dengan backend/Dockerfile):
# configs service + override compose (data/registry/oss/trace).
RUN set -eu; \
    for svc in core admin; do \
      mkdir -p /out/$svc/configs; \
      cp -r /src/app/$svc/service/configs/* /out/$svc/configs/; \
      cp /src/deploy/compose/$svc-data.yaml /out/$svc/configs/data.yaml; \
      for f in registry oss trace; do \
        cp /src/deploy/compose/$f.yaml /out/$svc/configs/$f.yaml; \
      done; \
    done

# ---------------------------------------------------------------------
# Stage 3 — ambil binary etcd dari GitHub release (tanpa pull quay.io)
# ---------------------------------------------------------------------
FROM docker.io/library/alpine:3.22 AS etcd-fetch

ARG TARGETARCH
ARG ETCD_VERSION=v3.6.8

RUN apk --no-cache add curl ca-certificates && \
    case "${TARGETARCH:-amd64}" in \
      amd64) arch=linux-amd64 ;; \
      arm64) arch=linux-arm64 ;; \
      *) echo "unsupported arch: ${TARGETARCH}" >&2; exit 1 ;; \
    esac && \
    curl -fSL --retry 3 -o /tmp/etcd.tar.gz \
      "https://github.com/etcd-io/etcd/releases/download/${ETCD_VERSION}/etcd-${ETCD_VERSION}-${arch}.tar.gz" && \
    mkdir -p /out && \
    tar -xzf /tmp/etcd.tar.gz -C /tmp && \
    install -m 0755 "/tmp/etcd-${ETCD_VERSION}-${arch}/etcd" /out/etcd && \
    install -m 0755 "/tmp/etcd-${ETCD_VERSION}-${arch}/etcdctl" /out/etcdctl

# ---------------------------------------------------------------------
# Stage 4 — ambil binary MinIO (image resmi sudah ditarik dari Docker Hub)
# ---------------------------------------------------------------------
FROM docker.io/library/alpine:3.22 AS minio-fetch

ARG TARGETARCH
ARG MINIO_VERSION=RELEASE.2025-09-07T16-13-09Z

RUN apk --no-cache add curl ca-certificates && \
    case "${TARGETARCH:-amd64}" in \
      amd64) arch=linux-amd64 ;; \
      arm64) arch=linux-arm64 ;; \
      *) echo "unsupported arch: ${TARGETARCH}" >&2; exit 1 ;; \
    esac && \
    bin="minio.${MINIO_VERSION}" && \
    curl -fSL --retry 3 -o "/tmp/${bin}" \
      "https://github.com/minio/minio/releases/download/${MINIO_VERSION}/minio.${arch}.${MINIO_VERSION}" && \
    curl -fSL --retry 3 -o "/tmp/${bin}.sha256sum" \
      "https://github.com/minio/minio/releases/download/${MINIO_VERSION}/minio.${arch}.${MINIO_VERSION}.sha256sum" && \
    cd /tmp && sha256sum -c "${bin}.sha256sum" && \
    mkdir -p /out && install -m 0755 "/tmp/${bin}" /out/minio

# ---------------------------------------------------------------------
# Stage 5 — runtime gabungan
# ---------------------------------------------------------------------
FROM docker.io/library/alpine:3.22

ARG APP_VERSION=1.0.0
ENV TZ=Asia/Shanghai

RUN apk --no-cache add \
      nginx redis supervisor ca-certificates tzdata curl libcap && \
    mkdir -p /var/lib/etcd /var/lib/redis /var/lib/minio \
             /app/uploads /run/nginx /var/log/supervisor

# Binary & config backend
COPY --from=go-builder /out/core/  /opt/ghost/core/
COPY --from=go-builder /out/admin/ /opt/ghost/admin/
COPY --from=etcd-fetch /out/etcd    /usr/local/bin/etcd
COPY --from=etcd-fetch /out/etcdctl /usr/local/bin/etcdctl
COPY --from=minio-fetch /out/minio  /usr/local/bin/minio

# Frontend + nginx
COPY --from=web-builder /app/apps/admin/dist /usr/share/nginx/html
COPY deploy/coolify/nginx.conf /etc/nginx/nginx.conf

# Proses manager & entrypoint
COPY deploy/coolify/supervisord.conf /etc/supervisord.conf
COPY deploy/coolify/entrypoint.sh /opt/ghost/entrypoint.sh
COPY deploy/coolify/wait-for.sh /opt/ghost/wait-for.sh
RUN chmod +x /opt/ghost/entrypoint.sh /opt/ghost/wait-for.sh

# nginx (8080) = satu-satunya port publik via domain Coolify.
# Port 80 di dalam container = webhook/ADMS mesin fingerprint (dipublish ke 8085).
EXPOSE 8080 80

VOLUME ["/var/lib/etcd", "/var/lib/minio", "/app/uploads"]

ENTRYPOINT ["/opt/ghost/entrypoint.sh"]
CMD ["supervisord", "-c", "/etc/supervisord.conf", "-n"]