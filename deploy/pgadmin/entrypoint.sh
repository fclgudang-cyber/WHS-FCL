#!/bin/sh
# Bootstrap pgAdmin's .pgpass from environment variables, then hand over to
# the official image entrypoint.
set -e

SECRETS_DIR=/tmp/pgadmin-secrets
mkdir -p "$SECRETS_DIR"
umask 077

cat > "$SECRETS_DIR/.pgpass" <<EOF
${PGADMIN_AUTO_SERVER:-postgres}:${PGADMIN_AUTO_PORT:-5432}:*:${PGADMIN_AUTO_USER:-postgres}:${PGADMIN_AUTO_PASSWORD:-*Abcd123456}
EOF
chmod 600 "$SECRETS_DIR/.pgpass"

export PGPASS_FILE="$SECRETS_DIR/.pgpass"
exec /entrypoint.sh "$@"
