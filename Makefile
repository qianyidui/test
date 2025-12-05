.PHONY: db-up db-down db-status migrate-up migrate-down docker-up docker-down help

help:
	@echo "Farm App - Database Management Commands"
	@echo "========================================"
	@echo ""
	@echo "Database Setup:"
	@echo "  make docker-up          Start the Docker Compose MySQL instance"
	@echo "  make docker-down        Stop the Docker Compose MySQL instance"
	@echo "  make docker-logs        Show Docker Compose logs"
	@echo ""
	@echo "Migrations:"
	@echo "  make migrate-up         Run all pending migrations"
	@echo "  make migrate-down       Rollback the last migration"
	@echo "  make migrate-status     Show current migration status"
	@echo "  make migrate-fresh      Rollback all and run up again"
	@echo ""
	@echo "Database:"
	@echo "  make db-shell           Connect to MySQL shell"
	@echo "  make db-dump            Dump database to SQL file"
	@echo ""

docker-up:
	docker-compose up -d
	@echo "Waiting for MySQL to be ready..."
	@sleep 5
	docker-compose exec -T mysql mysqladmin ping -h localhost -u root -prootpass > /dev/null 2>&1 && echo "MySQL is ready!"

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f mysql

docker-status:
	docker-compose ps

migrate-up:
	@echo "Running migrations..."
	go run cmd/migrate/main.go -cmd up

migrate-down:
	@echo "Rolling back last migration..."
	go run cmd/migrate/main.go -cmd down -steps 1

migrate-status:
	@echo "Use this SQL query to check migration status:"
	@echo "SELECT version, dirty FROM schema_migrations ORDER BY version DESC LIMIT 1;"
	@docker-compose exec mysql mysql -u farm_user -pfarm_password farm_app -e "SELECT version, dirty FROM schema_migrations ORDER BY version DESC LIMIT 1;" 2>/dev/null || echo "Migrations not yet initialized"

migrate-fresh:
	@echo "Rolling back all migrations..."
	go run cmd/migrate/main.go -cmd down
	@echo "Running all migrations..."
	go run cmd/migrate/main.go -cmd up
	@echo "Database reset complete!"

db-shell:
	docker-compose exec mysql mysql -u farm_user -pfarm_password farm_app

db-dump:
	docker-compose exec -T mysql mysqldump -u farm_user -pfarm_password farm_app > farm_app_dump.sql
	@echo "Database dumped to farm_app_dump.sql"

db-seed:
	@echo "Database will be seeded with sample data during migration-up"

build-migrate:
	go build -o bin/migrate cmd/migrate/main.go

clean:
	rm -rf bin/

.DEFAULT_GOAL := help
