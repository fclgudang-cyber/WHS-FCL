#!/bin/sh
# Tunggu sampai beberapa host:port bisa dihubungi (TCP).
# Dipakai supervisord sebelum start core/admin service.
# usage: wait-for.sh host:port [host:port ...]
set -eu

for target in "$@"; do
  host=${target%%:*}
  port=${target##*:}
  i=0
  until nc -z "$host" "$port" 2>/dev/null; do
    i=$((i + 1))
    if [ "$i" -ge 180 ]; then
      echo "[wait-for] timeout menunggu $target" >&2
      exit 1
    fi
    sleep 1
  done
  echo "[wait-for] $target siap"
done