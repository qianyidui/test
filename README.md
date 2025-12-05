# Farm App

A full-stack farm marketplace application featuring product catalog, categories, and farm information management.

## Project Structure

```
.
├── migrations/           # Database migration files
│   ├── 000001_create_categories_table.{up,down}.sql
│   ├── 000002_create_products_table.{up,down}.sql
│   ├── 000003_create_farm_info_table.{up,down}.sql
│   ├── 000004_seed_categories.{up,down}.sql
│   ├── 000005_seed_products.{up,down}.sql
│   └── 000006_seed_farm_info.{up,down}.sql
├── cmd/
│   └── migrate/         # Database migration CLI tool
│       └── main.go
├── docker-compose.yml   # MySQL database service
├── Makefile             # Build and migration commands
├── go.mod               # Go module definition
├── SCHEMA.md            # Database schema documentation
├── MIGRATIONS.md        # Migration guide and troubleshooting
└── README.md            # This file
```

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for running migrations)

### Setup

1. **Start the database:**

```bash
make docker-up
```

2. **Run migrations:**

```bash
make migrate-up
```

3. **Verify the database:**

```bash
make db-shell
SHOW TABLES;
SELECT * FROM categories;
SELECT * FROM products LIMIT 5;
SELECT * FROM farm_info;
```

## Database Schema

The application uses a MySQL database with three main tables:

### Categories
Organizes products into logical groupings (Vegetables, Fruits, Dairy, etc.)

**Fields:**
- id, name, description, slug, icon_url, timestamps

### Products
Individual farm products with pricing, images, and inventory

**Fields:**
- id, category_id, name, description, price, sku, stock_quantity, image_url, slug, is_featured, status, timestamps

### Farm Info
Farm profile and overview information

**Fields:**
- id, farm_name, description, overview_content, address, contact info, location coordinates, mission_statement, farming_practices, certifications, timestamps

For complete schema details, see [SCHEMA.md](./SCHEMA.md)

## Database Commands

### Makefile Targets

```bash
# Database Setup
make docker-up              # Start MySQL container
make docker-down            # Stop MySQL container
make docker-status          # Show container status
make docker-logs            # View container logs

# Migrations
make migrate-up             # Apply all pending migrations
make migrate-down           # Rollback last migration
make migrate-status         # Show migration status
make migrate-fresh          # Reset and reapply all migrations

# Database Access
make db-shell               # Connect to MySQL shell
make db-dump                # Export database to SQL file
```

For detailed migration documentation, see [MIGRATIONS.md](./MIGRATIONS.md)

## Sample Data

After running migrations, the database is pre-populated with:

- **5 Categories:** Vegetables, Fruits, Grains & Cereals, Dairy & Eggs, Honey & Jams
- **12 Products:** Fresh produce, dairy, eggs, honey, and more across categories
- **1 Farm Profile:** Sunny Valley Organic Farm with complete information

## Development Workflow

### Running Migrations in Development

```bash
# Apply all pending migrations
make migrate-up

# Rollback to test down migrations
make migrate-down

# Reset database to clean state
make migrate-fresh
```

### Creating New Migrations

1. Create migration files following the naming convention:
   ```bash
   touch migrations/000007_description.up.sql
   touch migrations/000007_description.down.sql
   ```

2. Write SQL changes in the `.up.sql` file

3. Write rollback SQL in the `.down.sql` file

4. Apply with `make migrate-up`

### Accessing the Database

```bash
# Interactive MySQL shell
make db-shell

# Export database
make db-dump  # Creates farm_app_dump.sql
```

## Migration Details

The migrations are organized in two phases:

**Phase 1: Schema (Migrations 000001-000003)**
- Creates categories, products, and farm_info tables
- Sets up indexes and foreign keys
- Defines table structure and constraints

**Phase 2: Seed Data (Migrations 000004-000006)**
- Populates sample categories
- Adds sample products across categories
- Inserts farm profile information

This separation allows for schema-only deployments if needed.

## Architecture

### Migration Tooling

The project uses [golang-migrate](https://github.com/golang-migrate/migrate) for version control:

- **Source:** File-based SQL migrations in `migrations/` directory
- **Driver:** MySQL 8.0
- **Tool:** Go CLI at `cmd/migrate/main.go`
- **Tracking:** Automatic `schema_migrations` table

### Database Connection

- **Default Host:** localhost:3306
- **Database:** farm_app
- **User:** farm_user
- **Password:** farm_password
- **Docker Service:** MySQL 8.0 via docker-compose.yml

## Configuration

### Docker Compose

The `docker-compose.yml` file configures:
- MySQL 8.0 image
- Database, user, and password
- Port mapping (3306:3306)
- Volume for data persistence
- Health checks

### Migration Configuration

The `cmd/migrate/main.go` binary accepts:
- `-db` - Database URL (default: MySQL on localhost)
- `-cmd` - Command: up, down, or force
- `-steps` - Number of steps to migrate (0 = all)

Override default settings:

```bash
go run cmd/migrate/main.go -cmd up -db "mysql://user:pass@host/db"
```

## Troubleshooting

### Database connection fails

```bash
# Check Docker status
make docker-status

# View logs
make docker-logs

# Restart
make docker-down
make docker-up
```

### Dirty migration state

```bash
# View current state
make migrate-status

# Force to specific version (check MIGRATIONS.md for details)
go run cmd/migrate/main.go -cmd force <version>
```

### Sample data not showing

```bash
# Verify all migrations ran
make db-shell
SELECT version FROM schema_migrations ORDER BY version;

# Re-seed if needed
make migrate-fresh
```

## Next Steps

- Implement API endpoints to query products and categories
- Add product filtering and search functionality
- Create admin interface for managing products and farm info
- Add image upload and storage
- Implement shopping cart and checkout functionality
- Add user authentication and profiles

## Documentation

- [SCHEMA.md](./SCHEMA.md) - Complete database schema documentation
- [MIGRATIONS.md](./MIGRATIONS.md) - Migration guide and advanced usage

## License

All rights reserved - Farm App © 2024
