#!/usr/bin/env bash
# Runs every migration up, down and up on a temporary database in the test environment.
set -euo pipefail
cd "$(dirname "$0")/.."

DB=migration_check
psql_test() {
  docker compose -p quizbattle-test --env-file deploy/test.env -f deploy/docker-compose.dev.yml \
    exec -T postgres sh -c 'psql -q -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" "$@"' psql "$@"
}
run() { local f; for f in "$@"; do psql_test -1 -d "$DB" < "$f" || { echo "failed: $f" >&2; exit 1; }; done; }
tables() { psql_test -d "$DB" -Atc "SELECT count(*) FROM pg_tables WHERE schemaname = 'public'"; }
drop() { psql_test -d postgres -c "DROP DATABASE IF EXISTS $DB"; }

up=(backend/migrations/*.up.sql)
down=()
for f in "${up[@]}"; do down=("${f%.up.sql}.down.sql" ${down[@]+"${down[@]}"}); done
expected=$(cat "${up[@]}" | grep -c '^CREATE TABLE')

drop 2>/dev/null
psql_test -d postgres -c "CREATE DATABASE $DB"
trap drop EXIT

run "${up[@]}"
[ "$(tables)" = "$expected" ] || { echo "after up: $(tables) tables, expected $expected" >&2; exit 1; }
run "${down[@]}"
[ "$(tables)" = 0 ] || { echo "after down: $(tables) tables left" >&2; exit 1; }
run "${up[@]}"
[ "$(tables)" = "$expected" ] || { echo "after second up: $(tables) tables, expected $expected" >&2; exit 1; }
echo "migrations ok: $expected tables"
