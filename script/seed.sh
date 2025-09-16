#! /bin/sh

rm ./internal/infrastructure/database/migration/seed/.env
cp .env ./internal/infrastructure/database/migration/seed
go run ./internal/infrastructure/database/migration/seed


