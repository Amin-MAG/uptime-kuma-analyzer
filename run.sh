#!/bin/bash
set -e

DB_PATH="${1:-./kuma.db}"

if [ ! -f "$DB_PATH" ]; then
    echo "Error: database file not found: $DB_PATH"
    echo "Usage: ./run.sh [path/to/kuma.db]"
    exit 1
fi

docker build -t uptime-analyzer . -q

docker run --rm -it \
    -v "$(cd "$(dirname "$DB_PATH")" && pwd)/$(basename "$DB_PATH"):/app/kuma.db:ro" \
    --entrypoint /bin/sh \
    uptime-analyzer
