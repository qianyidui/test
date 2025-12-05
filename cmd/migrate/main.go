package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var (
		dbURL    string
		command  string
		steps    int
	)

	flag.StringVar(&dbURL, "db", "mysql://farm_user:farm_password@tcp(localhost:3306)/farm_app", "Database URL for migrations")
	flag.StringVar(&command, "cmd", "up", "Migration command: up, down, or force")
	flag.IntVar(&steps, "steps", 0, "Number of steps to migrate (0 = all)")
	flag.Parse()

	migrationsPath := "file://./migrations"

	m, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		log.Fatalf("Failed to create migration instance: %v", err)
	}
	defer m.Close()

	switch command {
	case "up":
		if steps > 0 {
			if err := m.Steps(steps); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Migration up failed: %v", err)
			}
		} else {
			if err := m.Up(); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Migration up failed: %v", err)
			}
		}
		fmt.Println("Migrations applied successfully")

	case "down":
		if steps > 0 {
			if err := m.Steps(-steps); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Migration down failed: %v", err)
			}
		} else {
			if err := m.Down(); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Migration down failed: %v", err)
			}
		}
		fmt.Println("Migrations rolled back successfully")

	case "force":
		version := flag.NArg()
		if version == 0 {
			log.Fatal("Force command requires a version number")
		}
		v, err := m.Force(version)
		if err != nil {
			log.Fatalf("Force migration to version %d failed: %v", v, err)
		}
		fmt.Printf("Forced migration to version %d\n", v)

	default:
		log.Fatalf("Unknown command: %s. Use 'up', 'down', or 'force'", command)
	}
}
