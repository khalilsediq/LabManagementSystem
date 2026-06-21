#!/usr/bin/env bash
# Start the project-local PostgreSQL cluster on port 5433.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
BIN="$ROOT/tools/pg/pgsql/bin"
PGDATA_W="$(cygpath -w "$ROOT/backend/.pgdata")"
PGLOG_W="$(cygpath -w "$ROOT/backend/.pglog")"
PORT="${LMS_DB_PORT:-5433}"

"$BIN/pg_ctl.exe" -D "$PGDATA_W" -l "$PGLOG_W" \
  -o "-p $PORT -c listen_addresses=127.0.0.1" -w start
echo "PostgreSQL listening on 127.0.0.1:$PORT"
