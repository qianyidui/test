# Database Migrations Guide

## Overview

This project uses **golang-migrate** for database version control. Migrations are SQL files stored in the `migrations/` directory following the pattern:

```
NNNNN_description.up.sql     (up migration - applies changes)
NNNNN_description.down.sql   (down migration - reverts changes)
```

## Migration Files

### Schema Migrations

| Version | Description | Tables Created |
|---------|-------------|-----------------|
| 000001 | Create categories table | `categories` |
| 000002 | Create products table | `products` |
| 000003 | Create farm_info table | `farm_info` |

### Seed Migrations

| Version | Description | Data Seeded |
|---------|-------------|-------------|
| 000004 | Seed categories | 5 sample categories |
| 000005 | Seed products | 12 sample products |
| 000006 | Seed farm_info | 1 farm profile |

## Quick Start

### 1. Start the Docker MySQL Instance

```bash
make docker-up
```

This starts MySQL 8.0 and waits for it to be ready.

**Connection Details:**
- Host: localhost
- Port: 3306
- Database: farm_app
- User: farm_user
- Password: farm_password
- Root Password: rootpass

### 2. Run All Migrations

```bash
make migrate-up
```

This applies all pending migrations in order, creating tables and seeding sample data.

### 3. Verify Schema

```bash
make db-shell
```

Once in the MySQL shell:

```sql
SHOW TABLES;
DESCRIBE categories;
DESCRIBE products;
DESCRIBE farm_info;
SELECT COUNT(*) FROM categories;
SELECT COUNT(*) FROM products;
SELECT COUNT(*) FROM farm_info;
```

## Makefile Commands

### Database Setup

```bash
make docker-up           # Start Docker Compose MySQL instance
make docker-down         # Stop Docker Compose MySQL instance
make docker-status       # Show Docker container status
make docker-logs         # View Docker logs
```

### Migrations

```bash
make migrate-up          # Apply all pending migrations
make migrate-down        # Rollback the last migration (1 step)
make migrate-status      # Show current migration version
make migrate-fresh       # Rollback all and run up again
```

### Database Access

```bash
make db-shell            # Connect to MySQL interactive shell
make db-dump             # Export database to SQL file
```

## Advanced Migration Usage

### Run Multiple Steps

Using the Go binary directly:

```bash
# Apply next 2 migrations
go run cmd/migrate/main.go -cmd up -steps 2

# Rollback last 3 migrations
go run cmd/migrate/main.go -cmd down -steps 3
```

### Specify Custom Database URL

```bash
go run cmd/migrate/main.go \
  -cmd up \
  -db "mysql://user:password@tcp(hostname:3306)/database_name"
```

### Force Migration to Specific Version

```bash
# Force to version 000004 (useful if schema_migrations table is corrupted)
go run cmd/migrate/main.go -cmd force 4
```

### Build Migration Binary

```bash
make build-migrate       # Creates bin/migrate executable

# Use the binary
./bin/migrate -cmd up
./bin/migrate -cmd down -steps 1
```

## Migration Structure

### Creating a New Migration

1. Create up and down SQL files:

```bash
# Naming convention: NNNNN_description.{up,down}.sql
touch migrations/000007_add_new_column.up.sql
touch migrations/000007_add_new_column.down.sql
```

2. Write your changes in the `.up.sql` file:

```sql
ALTER TABLE products ADD COLUMN category_slug VARCHAR(255);
CREATE INDEX idx_products_category_slug ON products(category_slug);
```

3. Write the rollback in the `.down.sql` file:

```sql
DROP INDEX idx_products_category_slug ON products;
ALTER TABLE products DROP COLUMN category_slug;
```

4. Run migrations:

```bash
make migrate-up
```

## Current Database State

After running `make migrate-up`, your database will contain:

**Tables:**
- `categories` - 5 sample categories
- `products` - 12 sample products across categories
- `farm_info` - 1 farm profile
- `schema_migrations` - Tracks applied migrations (auto-created)

**Total Records:**
- 5 categories
- 12 products
- 1 farm profile

## Troubleshooting

### MySQL Connection Failed

```bash
# Verify Docker is running
docker-compose ps

# Check MySQL logs
make docker-logs

# Restart MySQL
make docker-down
make docker-up
```

### Dirty Migration State

If you see "Dirty database detected", the migrations need to be forced:

```bash
# Check current migration version
make migrate-status

# Force to the last successful version
go run cmd/migrate/main.go -cmd force <version>

# Then retry migration
make migrate-up
```

### Reset Everything

```bash
# Stop containers and remove volumes
make docker-down

# Start fresh
make docker-up
make migrate-up
```

## Migration Conventions

- **Number Format**: Zero-padded 6 digits (000001, 000002, etc.)
- **Naming**: Descriptive, lowercase with hyphens
- **Order**: Schema migrations first, then seed migrations
- **Atomicity**: Each migration should be self-contained
- **Reversibility**: Always provide a valid down migration

## Best Practices

1. **Always include both up and down migrations** - Never create up-only migrations
2. **Test rollback locally** - Run `make migrate-down` to ensure it works
3. **Keep migrations small** - One logical change per migration file
4. **Never edit existing migrations** - Create new migrations for changes
5. **Use IF EXISTS/IF NOT EXISTS** - Handle idempotency gracefully
6. **Seed data separately** - Keep schema and data migrations distinct

## Integration with Application

To integrate migrations into your Go application:

```go
import (
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func runMigrations(dbURL string) error {
	m, err := migrate.New("file://./migrations", dbURL)
	if err != nil {
		return err
	}
	defer m.Close()
	
	if err = m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}
```

## Schema Diagram

```
categories
├── id (PK)
├── name
├── slug
└── ...

products
├── id (PK)
├── category_id (FK → categories)
├── name
├── price
├── image_url
└── ...

farm_info
├── id (PK)
├── farm_name
├── address
├── city
└── ...
```
