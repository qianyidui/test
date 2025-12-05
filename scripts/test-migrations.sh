#!/bin/bash

# Test migration up and down functionality
# This script verifies that migrations work correctly

set -e

echo "🧪 Testing Database Migrations"
echo "=============================="
echo ""

cd "$(dirname "${BASH_SOURCE[0]}")/.."

# Test migrate up
echo "Testing: migrate up"
go run cmd/migrate/main.go -cmd up
echo "✓ Migration up successful"
echo ""

# Query to verify data
echo "Verifying data..."
CATEGORIES=$(docker-compose exec -T mysql mysql -u farm_user -pfarm_password farm_app -e "SELECT COUNT(*) FROM categories;" -N -s)
PRODUCTS=$(docker-compose exec -T mysql mysql -u farm_user -pfarm_password farm_app -e "SELECT COUNT(*) FROM products;" -N -s)
FARM_INFO=$(docker-compose exec -T mysql mysql -u farm_user -pfarm_password farm_app -e "SELECT COUNT(*) FROM farm_info;" -N -s)

echo "  Categories: $CATEGORIES"
echo "  Products: $PRODUCTS"
echo "  Farm Info: $FARM_INFO"
echo ""

if [ "$CATEGORIES" = "5" ] && [ "$PRODUCTS" = "12" ] && [ "$FARM_INFO" = "1" ]; then
    echo "✓ Data verified successfully"
else
    echo "✗ Data verification failed"
    exit 1
fi

echo ""
echo "Testing: migrate down (1 step)"
go run cmd/migrate/main.go -cmd down -steps 1
echo "✓ Migration down successful"
echo ""

echo "Testing: migrate up (to restore state)"
go run cmd/migrate/main.go -cmd up
echo "✓ Migration up successful"
echo ""

echo "✅ All migration tests passed!"
