#!/bin/bash

# Farm App Database Setup Script
# This script sets up the complete development environment

set -e

echo "🚜 Farm App - Database Setup Script"
echo "===================================="
echo ""

# Check prerequisites
echo "✓ Checking prerequisites..."

if ! command -v docker &> /dev/null; then
    echo "✗ Docker is not installed. Please install Docker first."
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "✗ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

if ! command -v go &> /dev/null; then
    echo "✗ Go is not installed. Please install Go 1.21+ first."
    exit 1
fi

echo "  ✓ Docker installed"
echo "  ✓ Docker Compose installed"
echo "  ✓ Go installed"
echo ""

# Start Docker Compose
echo "🐳 Starting Docker Compose..."
docker-compose up -d

echo "⏳ Waiting for MySQL to be ready..."
sleep 3
until docker-compose exec -T mysql mysqladmin ping -h localhost -u root -prootpass &> /dev/null; do
    echo "  Waiting for MySQL..."
    sleep 2
done
echo "✓ MySQL is ready"
echo ""

# Run migrations
echo "📦 Running database migrations..."
cd "$(dirname "${BASH_SOURCE[0]}")/.."
go run cmd/migrate/main.go -cmd up

if [ $? -eq 0 ]; then
    echo "✓ Migrations completed successfully"
else
    echo "✗ Migration failed"
    exit 1
fi

echo ""
echo "✅ Setup Complete!"
echo ""
echo "Database Details:"
echo "  Host: localhost"
echo "  Port: 3306"
echo "  Database: farm_app"
echo "  User: farm_user"
echo "  Password: farm_password"
echo ""
echo "Next steps:"
echo "  1. View database: make db-shell"
echo "  2. Check migrations: make migrate-status"
echo "  3. See all commands: make help"
echo ""
