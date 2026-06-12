#!/bin/sh
set -e

if [ "$ROLE" = "worker" ]; then
    exec air -c .air.worker.toml
else
    GOOSE_DRIVER=postgres goose -dir /app/db/migrations up
    GOOSE_DRIVER=postgres goose -dir /app/db/seeders -table goose_seed_version up
    exec air -c .air.toml
fi
