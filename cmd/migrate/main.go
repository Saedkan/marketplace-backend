package main

import (
    "fmt"
    "log"
    "os"

    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/postgres"
    "github.com/golang-migrate/migrate/v4/source/file"
    "github.com/joho/godotenv"
)

func main() {
    // Load .env
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found")
    }

    dbURL := os.Getenv("DATABASE_URL")
    if dbURL == "" {
        log.Fatal("DATABASE_URL not set")
    }

    // Выполняем миграции
    m, err := migrate.New("file://migrations", dbURL)
    if err != nil {
        log.Fatal("Failed to create migrate instance:", err)
    }

    // Проверяем аргументы командной строки
    args := os.Args[1:]
    if len(args) == 0 {
        log.Fatal("Please specify command: up, down, force, version")
    }

    switch args[0] {
    case "up":
        if err := m.Up(); err != nil && err != migrate.ErrNoChange {
            log.Fatal("Migration up failed:", err)
        }
        fmt.Println("✅ Migrations applied successfully")
    
    case "down":
        if err := m.Down(); err != nil && err != migrate.ErrNoChange {
            log.Fatal("Migration down failed:", err)
        }
        fmt.Println("✅ Last migration rolled back")
    
    case "force":
        if len(args) < 2 {
            log.Fatal("Please specify version: go run cmd/migrate/main.go force <version>")
        }
        version, _ := fmt.Sscanf(args[1], "%d", &version)
        if err := m.Force(version); err != nil {
            log.Fatal("Force migration failed:", err)
        }
        fmt.Printf("✅ Forced migration version to %d\n", version)
    
    case "version":
        version, dirty, err := m.Version()
        if err != nil {
            log.Fatal("Failed to get version:", err)
        }
        fmt.Printf("Current version: %d, Dirty: %v\n", version, dirty)
    
    default:
        log.Fatalf("Unknown command: %s", args[0])
    }
}