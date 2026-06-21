#!/usr/bin/env bash
# Stop the project-local PostgreSQL cluster.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
BIN="$ROOT/tools/pg/pgsql/bin"
PGDATA_W="$(cygpath -w "$ROOT/backend/.pgdata")"
"$BIN/pg_ctl.exe" -D "$PGDATA_W" -m fast stop
echo "PostgreSQL stopped"
