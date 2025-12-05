package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/example/farm/internal/dal"
	"github.com/example/farm/internal/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "modernc.org/sqlite"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./farm.db"
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := initDatabase(db); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	categoryDAL := dal.NewCategoryDAL(db)
	productDAL := dal.NewProductDAL(db)
	farmDAL := dal.NewFarmDAL(db)

	apiHandler := handlers.NewAPIHandler(categoryDAL, productDAL, farmDAL)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	apiHandler.RegisterRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func initDatabase(db *sql.DB) error {
	schema := `
    CREATE TABLE IF NOT EXISTS categories (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        description TEXT,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );

    CREATE TABLE IF NOT EXISTS products (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        description TEXT,
        price REAL NOT NULL,
        category_id INTEGER NOT NULL,
        stock INTEGER DEFAULT 0,
        image_url TEXT,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (category_id) REFERENCES categories(id)
    );

    CREATE TABLE IF NOT EXISTS farm (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        description TEXT,
        location TEXT,
        established INTEGER,
        owner_name TEXT,
        email TEXT,
        phone TEXT,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );

    INSERT OR IGNORE INTO categories (id, name, description) VALUES 
        (1, 'Vegetables', 'Fresh organic vegetables'),
        (2, 'Fruits', 'Seasonal fresh fruits'),
        (3, 'Dairy', 'Farm fresh dairy products');

    INSERT OR IGNORE INTO products (id, name, description, price, category_id, stock, image_url) VALUES 
        (1, 'Carrots', 'Organic carrots', 2.99, 1, 100, '/images/carrots.jpg'),
        (2, 'Tomatoes', 'Vine-ripened tomatoes', 3.49, 1, 75, '/images/tomatoes.jpg'),
        (3, 'Apples', 'Red delicious apples', 4.99, 2, 50, '/images/apples.jpg'),
        (4, 'Milk', 'Fresh whole milk', 3.99, 3, 30, '/images/milk.jpg');

    INSERT OR IGNORE INTO farm (id, name, description, location, established, owner_name, email, phone) VALUES 
        (1, 'Green Valley Farm', 'A family-owned organic farm dedicated to sustainable agriculture', 'Valley Springs, CA', 1985, 'John Smith', 'info@greenvalleyfarm.com', '555-0123');
    `

	_, err := db.Exec(schema)
	return err
}
