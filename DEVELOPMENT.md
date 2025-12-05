# Development Guide

This guide covers development workflows and best practices for the Farm App database.

## Environment Setup

### Automated Setup

Run the setup script to initialize everything:

```bash
chmod +x scripts/setup.sh
./scripts/setup.sh
```

This will:
1. Verify Docker, Docker Compose, and Go are installed
2. Start MySQL via Docker Compose
3. Run all database migrations
4. Verify the database is populated

### Manual Setup

If you prefer to set up manually:

```bash
# 1. Start MySQL
make docker-up

# 2. Wait for MySQL to be healthy
make docker-status

# 3. Run migrations
make migrate-up

# 4. Verify
make db-shell
SHOW TABLES;
```

## Daily Development Workflow

### Starting Development

```bash
# Ensure database is running
make docker-up

# Verify connection
make migrate-status
```

### Working with the Database

```bash
# Connect to MySQL shell
make db-shell

# Useful SQL commands
SELECT * FROM categories;
SELECT * FROM products WHERE category_id = 1;
SELECT COUNT(*) FROM products GROUP BY category_id;
```

### Resetting the Database

```bash
# Reset to clean state (removes all data)
make migrate-fresh

# Or manually:
make docker-down
make docker-up
make migrate-up
```

### Stopping Development

```bash
# Stop MySQL (keeps data)
make docker-down

# Full cleanup (removes data volume too)
make docker-down
docker volume rm $(docker volume ls -q | grep farm-app) 2>/dev/null || true
```

## Working with Migrations

### Creating a New Migration

1. **Create the migration files:**

```bash
touch migrations/000007_add_notes_column.up.sql
touch migrations/000007_add_notes_column.down.sql
```

2. **Write the UP migration** (apply changes):

```sql
-- migrations/000007_add_notes_column.up.sql
ALTER TABLE products ADD COLUMN notes TEXT;
CREATE INDEX idx_products_notes ON products(notes);
```

3. **Write the DOWN migration** (rollback changes):

```sql
-- migrations/000007_add_notes_column.down.sql
DROP INDEX idx_products_notes ON products;
ALTER TABLE products DROP COLUMN notes;
```

4. **Run the migration:**

```bash
make migrate-up
```

5. **Verify it worked:**

```bash
make db-shell
DESCRIBE products;  -- Should show the new notes column
```

### Testing Migrations

Use the provided test script:

```bash
chmod +x scripts/test-migrations.sh
./scripts/test-migrations.sh
```

Or test manually:

```bash
# Run a specific number of migrations
go run cmd/migrate/main.go -cmd up -steps 1

# Rollback to test down migrations
go run cmd/migrate/main.go -cmd down -steps 1

# Restore
go run cmd/migrate/main.go -cmd up
```

## Database Queries for Development

### View All Data

```sql
-- Count records by table
SELECT 'categories' as table_name, COUNT(*) as count FROM categories
UNION ALL
SELECT 'products', COUNT(*) FROM products
UNION ALL
SELECT 'farm_info', COUNT(*) FROM farm_info;

-- View categories
SELECT id, name, slug FROM categories;

-- View products with category names
SELECT 
    p.id,
    p.name,
    c.name as category,
    p.price,
    p.stock_quantity,
    p.status
FROM products p
JOIN categories c ON p.category_id = c.id
ORDER BY c.name, p.name;

-- View featured products
SELECT name, price FROM products WHERE is_featured = TRUE;

-- View farm info
SELECT farm_name, city, acres_farmed FROM farm_info;
```

### Insert Sample Data Manually

```sql
-- Add a new category
INSERT INTO categories (name, description, slug)
VALUES ('Herbs', 'Fresh culinary and medicinal herbs', 'herbs');

-- Add a product
INSERT INTO products (
    category_id, name, description, price, sku, stock_quantity, slug, status
) VALUES (
    1,
    'Fresh Basil',
    'Aromatic fresh basil for cooking',
    2.99,
    'BASIL-FRESH',
    50,
    'fresh-basil',
    'active'
);
```

### Update Existing Data

```sql
-- Update product price
UPDATE products SET price = 5.99 WHERE id = 1;

-- Mark product as featured
UPDATE products SET is_featured = TRUE WHERE name = 'Organic Tomatoes';

-- Update farm info
UPDATE farm_info SET acres_farmed = 300 WHERE id = 1;
```

### Delete Data

```sql
-- Delete a product (be careful!)
DELETE FROM products WHERE id = 13;

-- Delete a category (will fail if products exist due to foreign key)
DELETE FROM categories WHERE id = 1;
```

## Troubleshooting

### MySQL Connection Issues

**Problem:** "Can't connect to MySQL server on 'localhost'"

**Solution:**
```bash
# Check if Docker is running
docker ps

# Check if MySQL container is running
docker-compose ps

# View logs
make docker-logs

# Restart
make docker-down
make docker-up
```

### Migration Conflicts

**Problem:** "Dirty database detected"

This happens when a migration fails partway through.

**Solution:**
```bash
# Check what version it thinks it's at
make migrate-status

# Force to that version to reset the dirty flag
go run cmd/migrate/main.go -cmd force 6

# Try again
make migrate-up
```

### Data Not Showing

**Problem:** Tables exist but no data

**Solution:**
```bash
# Check migration status
make migrate-status

# Verify migrations ran
make db-shell
SELECT version FROM schema_migrations ORDER BY version;

# If seed migrations didn't run, run fresh
make migrate-fresh
```

### Port Already in Use

**Problem:** "Error response from daemon: Ports are not available"

**Solution:**
```bash
# Find what's using port 3306
lsof -i :3306

# Kill the process
kill -9 <PID>

# Or use a different port by editing docker-compose.yml
# Change "3306:3306" to "3307:3306"
```

## Advanced Usage

### Exporting Data

```bash
# Dump entire database
make db-dump
# Creates farm_app_dump.sql

# Dump specific table
docker-compose exec -T mysql mysqldump -u farm_user -pfarm_password farm_app products > products.sql
```

### Importing Data

```bash
# Restore from dump
docker-compose exec -T mysql mysql -u farm_user -pfarm_password farm_app < farm_app_dump.sql
```

### Viewing Schema

```bash
# Show create table statement
make db-shell
SHOW CREATE TABLE products\G

# Show table indexes
SHOW INDEXES FROM products;

# Show foreign keys
SELECT CONSTRAINT_NAME, TABLE_NAME, COLUMN_NAME, REFERENCED_TABLE_NAME, REFERENCED_COLUMN_NAME
FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
WHERE TABLE_NAME = 'products' AND REFERENCED_TABLE_NAME IS NOT NULL;
```

### Performance Testing

```bash
# Count rows in large tables
SELECT COUNT(*) FROM products;

# See index usage
EXPLAIN SELECT * FROM products WHERE slug = 'organic-tomatoes';

# See query execution time
SELECT * FROM products\G
```

## Git Workflow

### Committing Migration Files

Always commit migration files in order:

```bash
# After creating a new migration
git add migrations/000007_*.sql
git commit -m "Add migration: add notes column to products"
```

### Team Workflow

When pulling changes with new migrations:

```bash
# Pull latest code
git pull

# Run new migrations
make migrate-up

# Verify
make migrate-status
```

## Integration with Your Application

### Connecting in Go

```go
import "github.com/golang-migrate/migrate/v4"

func init() {
    // Run migrations on app startup
    m, err := migrate.New("file://./migrations", "mysql://user:pass@/db")
    if err != nil {
        panic(err)
    }
    m.Up() // Safely run pending migrations
}
```

### Connection String

The default connection string is:

```
mysql://farm_user:farm_password@tcp(localhost:3306)/farm_app
```

For different environments, create separate scripts or use environment variables.

## Performance Considerations

### Indexes

Migrations 000001-000003 create indexes on:
- `categories(slug)` - For URL lookups
- `products(category_id)` - For filtering by category
- `products(slug)` - For URL lookups
- `products(status)` - For filtering active/inactive
- `products(is_featured)` - For featured product listings
- `farm_info(farm_name)` - For farm lookup

### JSON Fields

The schema uses JSON for:
- `products.additional_images` - Array of image URLs
- `farm_info.gallery_images` - Array of gallery images
- `farm_info.social_media` - Social media links
- `farm_info.certifications` - Certification list

These are flexible but don't support traditional indexing.

## Maintenance

### Regular Tasks

- **Weekly:** Back up database to external storage
- **Monthly:** Review slow query logs
- **Quarterly:** Archive old data if needed

### Database Backups

```bash
# Create backup
make db-dump

# Backup to dated file
docker-compose exec -T mysql mysqldump -u farm_user -pfarm_password farm_app > farm_app_$(date +%Y%m%d).sql

# Compress for storage
gzip farm_app_*.sql
```

## Resources

- [golang-migrate Documentation](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate)
- [MySQL 8.0 Documentation](https://dev.mysql.com/doc/refman/8.0/en/)
- [Docker Compose Reference](https://docs.docker.com/compose/compose-file/)
