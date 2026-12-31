#!/usr/bin/env bash
# Runs every migration up, down and up on a temporary database in the test environment,
# then checks what that database must refuse. Start it with `make test-up`.
set -euo pipefail
cd "$(dirname "$0")/../.."

DB=migration_check
compose() { docker compose --progress quiet -p quizbattle-test --env-file infra/test.env -f infra/compose.dev.yml "$@"; }
psql_test() { compose exec -T postgres sh -c 'psql -q -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" "$@"' psql "$@"; }
drop() { psql_test -d postgres -c "DROP DATABASE IF EXISTS $DB"; }

migrate() {
  local log
  log=$(compose run --rm -T -e PGDATABASE="$DB" migrate "$@" 2>&1) || { echo "migrate $* failed: $log" >&2; exit 1; }
}
expect_tables() {
  local got
  got=$(psql_test -d "$DB" -Atc \
    "SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'schema_migrations'")
  [ "$got" = "$2" ] || { echo "after $1: $got tables, expected $2" >&2; exit 1; }
}

expected=$(cat backend/game/migrations/*.up.sql | grep -c '^CREATE TABLE')

drop 2>/dev/null
psql_test -d postgres -c "CREATE DATABASE $DB"
trap drop EXIT

migrate up
expect_tables up "$expected"
migrate down -all
expect_tables down 0
migrate up
expect_tables "second up" "$expected"
echo "migrations ok: $expected tables"

psql_test -d "$DB" < infra/scripts/check-constraints.sql
