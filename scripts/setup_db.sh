#!/bin/bash

# LightKid Database Setup Script
# Usage: ./setup_db.sh

set -e

# Default values (override with environment variables)
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-postgres}
DB_NAME=${DB_NAME:-lightkid}

echo "========================================="
echo "LightKid Database Setup"
echo "========================================="
echo "Host: $DB_HOST:$DB_PORT"
echo "Database: $DB_NAME"
echo "User: $DB_USER"
echo "========================================="

# Export password for psql
export PGPASSWORD=$DB_PASSWORD

# Check if database exists
DB_EXISTS=$(psql -h $DB_HOST -p $DB_PORT -U $DB_USER -tAc "SELECT 1 FROM pg_database WHERE datname='$DB_NAME'" postgres 2>/dev/null || echo "0")

if [ "$DB_EXISTS" != "1" ]; then
    echo "Creating database $DB_NAME..."
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -c "CREATE DATABASE $DB_NAME;" postgres
    echo "Database created successfully!"
else
    echo "Database $DB_NAME already exists."
fi

# Run migrations
echo ""
echo "Running migrations..."

for migration in migrations/*.sql; do
    echo "  Executing: $migration"
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f "$migration"
done

echo ""
echo "========================================="
echo "Database setup complete!"
echo "========================================="
