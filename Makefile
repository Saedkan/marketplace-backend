# Variables
DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

# Load .env file
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Default target
.PHONY: help
help:
	@echo "Available commands:"
	@echo "  make migrate-create NAME=<migration_name>  - Create new migration files"
	@echo "  make migrate-up                            - Apply all up migrations"
	@echo "  make migrate-down                          - Rollback last migration"
	@echo "  make migrate-down-all                      - Rollback all migrations"
	@echo "  make migrate-force VERSION=<version>       - Force set migration version"
	@echo "  make migrate-version                       - Show current migration version"
	@echo "  make migrate-fix VERSION=<version>         - Fix dirty migration"
	@echo "  make migrate-status                        - Show migration status"
	@echo "  make db-reset                              - Reset database (drop all tables)"
	@echo "  make db-seed                               - Seed database with test data"
	@echo "  make db-drop                               - Drop database"
	@echo "  make db-create                             - Create database"

# Create new migration files
.PHONY: migrate-create
migrate-create:
	@echo "Creating migration: $(NAME)"
	migrate create -ext sql -dir migrations -seq $(NAME)

# Apply all up migrations
.PHONY: migrate-up
migrate-up:
	@echo "Applying up migrations..."
	migrate -path migrations -database "$(DB_URL)" up

# Rollback last migration
.PHONY: migrate-down
migrate-down:
	@echo "Rolling back last migration..."
	migrate -path migrations -database "$(DB_URL)" down 1

# Rollback all migrations
.PHONY: migrate-down-all
migrate-down-all:
	@echo "Rolling back all migrations..."
	migrate -path migrations -database "$(DB_URL)" down -all

# Force set migration version (use when dirty state occurs)
.PHONY: migrate-force
migrate-force:
	@echo "Forcing migration version to: $(VERSION)"
	migrate -path migrations -database "$(DB_URL)" force $(VERSION)

# Show current migration version
.PHONY: migrate-version
migrate-version:
	@echo "Current migration version:"
	migrate -path migrations -database "$(DB_URL)" version

# Fix dirty migration
.PHONY: migrate-fix
migrate-fix:
	@echo "Fixing dirty migration at version: $(VERSION)"
	migrate -path migrations -database "$(DB_URL)" force $(VERSION)

# Show migration status
.PHONY: migrate-status
migrate-status:
	@echo "Migration status:"
	@psql $(DB_URL) -c "SELECT version, dirty FROM schema_migrations;"

# Reset database (drop all tables)
.PHONY: db-reset
db-reset:
	@echo "Resetting database..."
	make migrate-down-all
	make migrate-up
	make db-seed

# Seed database with test data
.PHONY: db-seed
db-seed:
	@echo "Seeding database..."
	@psql $(DB_URL) -c "INSERT INTO categories (name) VALUES ('Электроника'), ('Одежда'), ('Книги'), ('Дом и сад'), ('Спорт') ON CONFLICT (name) DO NOTHING;"
	@psql $(DB_URL) -c "INSERT INTO products (name, description, price, stock, category_id) VALUES ('iPhone 15 Pro Max', 'Новый iPhone с большим экраном', 1299.99, 8, 1), ('Samsung TV', '4K телевизор', 599.99, 5, 1), ('Футболка', 'Хлопковая футболка', 29.99, 100, 2), ('Go-программирование', 'Книга по Go', 49.99, 20, 3) ON CONFLICT DO NOTHING;"
	@echo "✅ Database seeded!"

# Drop database
.PHONY: db-drop
db-drop:
	@echo "Dropping database..."
	@dropdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(DB_NAME) || true

# Create database
.PHONY: db-create
db-create:
	@echo "Creating database..."
	@createdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(DB_NAME) || true

# Initialize fresh database
.PHONY: db-init
db-init:
	@echo "Initializing fresh database..."
	make db-drop || true
	make db-create
	make migrate-up
	make db-seed
	@echo "✅ Database initialized!"

# Run application
.PHONY: run
run:
	go run main.go

# Build application
.PHONY: build
build:
	go build -o bin/marketplace main.go

# Clean binaries
.PHONY: clean
clean:
	rm -rf bin/

# Install dependencies
.PHONY: deps
deps:
	go mod download
	go mod tidy