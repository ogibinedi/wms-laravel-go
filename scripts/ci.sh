#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

MODE="full"
for arg in "$@"; do
    case "$arg" in
        --fast)
            MODE="fast"
            ;;
        --no-build)
            MODE="no-build"
            ;;
        -h|--help)
            cat <<'EOF'
Usage: ./scripts/ci.sh [--fast | --no-build]

Options:
  --fast      Run gofmt check, go vet, and unit tests (./modules/...) only
  --no-build  Run checks, unit tests, and feature tests (./tests/...), skip builds
  (default)   Run all 6 stages including Vite build and Go binary build
EOF
            exit 0
            ;;
        *)
            echo "Unknown option: $arg" >&2
            echo "Usage: ./scripts/ci.sh [--fast | --no-build]" >&2
            exit 1
            ;;
    esac
done

echo "==> [1/6] Checking gofmt..."
UNFORMATTED="$(find . -name '*.go' -not -path './node_modules/*' -not -path './.git/*' -exec gofmt -l {} +)"
if [[ -n "$UNFORMATTED" ]]; then
    echo "Unformatted Go files found:" >&2
    echo "$UNFORMATTED" >&2
    echo "Run 'gofmt -w .' to format them." >&2
    exit 1
fi

echo "==> [2/6] Running go vet ./..."
go vet ./...

echo "==> [3/6] Running unit tests (./modules/...)..."
go test ./modules/...

if [[ "$MODE" == "fast" ]]; then
    echo "Fast CI passed."
    exit 0
fi

PREFIX="${PREFIX:-/data/data/com.termux/files/usr}"
DATADIR="$PREFIX/var/lib/mysql"
SOCK="$PREFIX/var/run/mysqld.sock"
STARTED_DB=0
DB_PID=""

db_ready() {
    mariadb-admin -u root --socket="$SOCK" ping >/dev/null 2>&1
}

cleanup() {
    if [[ "$STARTED_DB" -eq 1 && -n "$DB_PID" ]]; then
        echo "Stopping temporary MariaDB (PID $DB_PID)..."
        kill "$DB_PID" 2>/dev/null || true
        wait "$DB_PID" 2>/dev/null || true
    fi
}
trap cleanup EXIT INT TERM

if ! db_ready; then
    mkdir -p storage/logs
    echo "==> Starting MariaDB for feature tests..."
    mariadbd --datadir="$DATADIR" >storage/logs/mariadb.log 2>&1 &
    DB_PID=$!
    STARTED_DB=1

    for _ in $(seq 1 20); do
        if db_ready; then
            break
        fi
        sleep 1
    done

    if ! db_ready; then
        echo "Failed to start MariaDB. Check storage/logs/mariadb.log" >&2
        exit 1
    fi
fi

echo "==> [4/6] Running feature tests (./tests/...)..."
go test ./tests/...

if [[ "$MODE" == "no-build" ]]; then
    echo "CI (without build) passed."
    exit 0
fi

echo "==> [5/6] Building frontend assets (npm run build)..."
npm run build

echo "==> [6/6] Building Go binary (./app)..."
APP_VERSION="$(git describe --tags --exact-match 2>/dev/null || git describe --tags --always --dirty 2>/dev/null || echo dev)"
GIT_COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo none)"
BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
go build -ldflags "-s -w -X app/buildinfo.Version=${APP_VERSION} -X app/buildinfo.Commit=${GIT_COMMIT} -X app/buildinfo.BuildTime=${BUILD_TIME}" -o app .

echo "Full CI passed (${APP_VERSION} @ ${GIT_COMMIT})."
