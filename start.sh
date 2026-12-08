#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

PORT="${1:-8000}"
PREFIX="${PREFIX:-/data/data/com.termux/files/usr}"
DATADIR="$PREFIX/var/lib/mysql"
SOCK="$PREFIX/var/run/mysqld.sock"
STARTED_DB=0
DB_PID=""
STARTED_REDIS=0
REDIS_PID=""

db_ready() {
    mariadb-admin -u root --socket="$SOCK" ping >/dev/null 2>&1
}

redis_ready() {
    command -v redis-cli >/dev/null 2>&1 && redis-cli ping >/dev/null 2>&1
}

needs_redis() {
    [[ -f .env ]] && grep -qE '^(CACHE_STORE|SESSION_DRIVER|QUEUE_CONNECTION)=.*redis' .env
}

cleanup() {
    if [[ "$STARTED_REDIS" -eq 1 && -n "$REDIS_PID" ]]; then
        echo "Menghentikan Redis (PID $REDIS_PID)..."
        kill "$REDIS_PID" 2>/dev/null || true
        wait "$REDIS_PID" 2>/dev/null || true
    fi
    if [[ "$STARTED_DB" -eq 1 && -n "$DB_PID" ]]; then
        echo ""
        echo "Menghentikan MariaDB (PID $DB_PID)..."
        kill "$DB_PID" 2>/dev/null || true
        wait "$DB_PID" 2>/dev/null || true
    fi
}
trap cleanup EXIT INT TERM

if ! db_ready; then
    mkdir -p storage/logs
    echo "Menyalakan MariaDB..."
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
        echo "Gagal menyalakan MariaDB. Cek storage/logs/mariadb.log" >&2
        exit 1
    fi
fi

if needs_redis && ! redis_ready; then
    if command -v redis-server >/dev/null 2>&1; then
        mkdir -p storage/logs
        echo "Menyalakan Redis..."
        redis-server --daemonize no >storage/logs/redis.log 2>&1 &
        REDIS_PID=$!
        STARTED_REDIS=1

        for _ in $(seq 1 10); do
            if redis_ready; then
                break
            fi
            sleep 0.5
        done

        if ! redis_ready; then
            echo "Peringatan: Redis belum merespons, cek storage/logs/redis.log" >&2
        fi
    else
        echo "Peringatan: .env meminta Redis, tetapi redis-server tidak ditemukan." >&2
    fi
fi

if [[ ! -f public/build/manifest.json ]]; then
    echo "Build aset frontend..."
    npm run build
fi

if [[ ! -x ./app ]]; then
    echo "Build binary Go..."
    APP_VERSION="$(git describe --tags --exact-match 2>/dev/null || git describe --tags --always --dirty 2>/dev/null || echo dev)"
    GIT_COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo none)"
    BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    go build -ldflags "-s -w -X app/buildinfo.Version=${APP_VERSION} -X app/buildinfo.Commit=${GIT_COMMIT} -X app/buildinfo.BuildTime=${BUILD_TIME}" -o app .
fi

./app migrate

echo "Buka di browser HP: http://127.0.0.1:${PORT}"
echo "Tekan Ctrl+C untuk menghentikan server."
./app serve --port "$PORT"
