#!/bin/bash
set -e

echo "Running Database Migrations..."
migrate -path /app/migrations -database "$DB_CONNSTRING" up

echo "Migrations complete. Starting Go Application..."
exec /app/main
