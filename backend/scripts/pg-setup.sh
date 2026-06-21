#!/usr/bin/env bash
# Download a portable PostgreSQL 16 (no admin, no system install) and initialise
# a project-local cluster under backend/.pgdata listening on port 5433.
# Idempotent: re-running will not re-download or re-init if already present.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
PG_VER="16.4.0"
PGTOOLS="$ROOT/tools/pg"
BIN="$PGTOOLS/pgsql/bin"
PGDATA="$ROOT/backend/.pgdata"
PORT="${LMS_DB_PORT:-5433}"

mkdir -p "$PGTOOLS"

if [ ! -x "$BIN/initdb.exe" ]; then
  echo "Downloading portable PostgreSQL $PG_VER ..."
  JAR="embedded-postgres-binaries-windows-amd64-$PG_VER.jar"
  URL="https://repo1.maven.org/maven2/io/zonky/test/postgres/embedded-postgres-binaries-windows-amd64/$PG_VER/$JAR"
  curl -fSL -o "$PGTOOLS/$JAR" "$URL"
  rm -rf "$PGTOOLS/jar_extracted" "$PGTOOLS/pgsql"
  mkdir -p "$PGTOOLS/jar_extracted" "$PGTOOLS/pgsql"
  unzip -oq "$PGTOOLS/$JAR" -d "$PGTOOLS/jar_extracted"
  TXZ="$(find "$PGTOOLS/jar_extracted" -name '*.txz' | head -1)"
  tar -xf "$TXZ" -C "$PGTOOLS/pgsql"
  echo "Extracted PostgreSQL binaries to $PGTOOLS/pgsql"
fi

if [ ! -f "$PGDATA/PG_VERSION" ]; then
  echo "Initialising cluster at $PGDATA ..."
  PGDATA_W="$(cygpath -w "$PGDATA")"
  "$BIN/initdb.exe" -D "$PGDATA_W" --username=postgres --auth=trust \
    --encoding=UTF8 --locale-provider=libc --locale=C
  echo "Cluster initialised. Start it with: bash backend/scripts/pg-start.sh"
else
  echo "Cluster already initialised at $PGDATA"
fi

echo "Done. Port: $PORT"
