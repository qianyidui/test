package dal

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:dal_test_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		t.Fatalf("Failed to enable foreign keys: %v", err)
	}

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
    `

	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("Failed to create schema: %v", err)
	}

	return db
}

func seedTestData(t *testing.T, db *sql.DB) {
	now := time.Now()

	_, err := db.Exec(`
        INSERT INTO categories (id, name, description, created_at, updated_at) VALUES 
        (1, 'Vegetables', 'Fresh organic vegetables', ?, ?),
        (2, 'Fruits', 'Seasonal fresh fruits', ?, ?)
    `, now, now, now, now)
	if err != nil {
		t.Fatalf("Failed to seed categories: %v", err)
	}

	_, err = db.Exec(`
        INSERT INTO products (id, name, description, price, category_id, stock, image_url, created_at, updated_at) VALUES 
        (1, 'Carrots', 'Organic carrots', 2.99, 1, 100, '/images/carrots.jpg', ?, ?),
        (2, 'Tomatoes', 'Vine-ripened tomatoes', 3.49, 1, 75, '/images/tomatoes.jpg', ?, ?),
        (3, 'Apples', 'Red delicious apples', 4.99, 2, 50, '/images/apples.jpg', ?, ?)
    `, now, now, now, now, now, now)
	if err != nil {
		t.Fatalf("Failed to seed products: %v", err)
	}

	_, err = db.Exec(`
        INSERT INTO farm (id, name, description, location, established, owner_name, email, phone, created_at, updated_at) VALUES 
        (1, 'Green Valley Farm', 'A family-owned organic farm', 'Valley Springs, CA', 1985, 'John Smith', 'info@greenvalleyfarm.com', '555-0123', ?, ?)
    `, now, now)
	if err != nil {
		t.Fatalf("Failed to seed farm: %v", err)
	}
}

func TestCategoryDAL_GetAllCategories(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	seedTestData(t, db)

	dal := NewCategoryDAL(db)

	t.Run("Get all categories without count", func(t *testing.T) {
		categories, err := dal.GetAllCategories(false)
		if err != nil {
			t.Fatalf("Failed to get categories: %v", err)
		}

		if len(categories) != 2 {
			t.Errorf("Expected 2 categories, got %d", len(categories))
		}

		if categories[0].ProductCount != 0 {
			t.Errorf("Expected product count to be 0, got %d", categories[0].ProductCount)
		}
	})

	t.Run("Get all categories with count", func(t *testing.T) {
		categories, err := dal.GetAllCategories(true)
		if err != nil {
			t.Fatalf("Failed to get categories: %v", err)
		}

		if len(categories) != 2 {
			t.Errorf("Expected 2 categories, got %d", len(categories))
		}

		vegCat := categories[1]
		if vegCat.Name == "Vegetables" && vegCat.ProductCount != 2 {
			t.Errorf("Expected Vegetables category to have 2 products, got %d", vegCat.ProductCount)
		}
	})
}

func TestCategoryDAL_GetCategoryByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	seedTestData(t, db)

	dal := NewCategoryDAL(db)

	t.Run("Get existing category", func(t *testing.T) {
		category, err := dal.GetCategoryByID(1)
		if err != nil {
			t.Fatalf("Failed to get category: %v", err)
		}

		if category == nil {
			t.Fatal("Expected category, got nil")
		}

		if category.Name != "Vegetables" {
			t.Errorf("Expected category name 'Vegetables', got '%s'", category.Name)
		}
	})

	t.Run("Get non-existing category", func(t *testing.T) {
		category, err := dal.GetCategoryByID(999)
		if err != nil {
			t.Fatalf("Failed to get category: %v", err)
		}

		if category != nil {
			t.Errorf("Expected nil category, got %+v", category)
		}
	})
}

func TestProductDAL_GetProducts(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	seedTestData(t, db)

	dal := NewProductDAL(db)

	t.Run("Get all products", func(t *testing.T) {
		products, total, err := dal.GetProducts(0, 1, 10)
		if err != nil {
			t.Fatalf("Failed to get products: %v", err)
		}

		if len(products) != 3 {
			t.Errorf("Expected 3 products, got %d", len(products))
		}

		if total != 3 {
			t.Errorf("Expected total 3, got %d", total)
		}
	})

	t.Run("Get products by category", func(t *testing.T) {
		products, total, err := dal.GetProducts(1, 1, 10)
		if err != nil {
			t.Fatalf("Failed to get products: %v", err)
		}

		if len(products) != 2 {
			t.Errorf("Expected 2 products, got %d", len(products))
		}

		if total != 2 {
			t.Errorf("Expected total 2, got %d", total)
		}
	})

	t.Run("Get products with pagination", func(t *testing.T) {
		products, total, err := dal.GetProducts(0, 1, 2)
		if err != nil {
			t.Fatalf("Failed to get products: %v", err)
		}

		if len(products) != 2 {
			t.Errorf("Expected 2 products, got %d", len(products))
		}

		if total != 3 {
			t.Errorf("Expected total 3, got %d", total)
		}
	})

	t.Run("Get products page 2", func(t *testing.T) {
		products, total, err := dal.GetProducts(0, 2, 2)
		if err != nil {
			t.Fatalf("Failed to get products: %v", err)
		}

		if len(products) != 1 {
			t.Errorf("Expected 1 product, got %d", len(products))
		}

		if total != 3 {
			t.Errorf("Expected total 3, got %d", total)
		}
	})
}

func TestProductDAL_GetProductByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	seedTestData(t, db)

	dal := NewProductDAL(db)

	t.Run("Get existing product", func(t *testing.T) {
		product, category, err := dal.GetProductByID(1)
		if err != nil {
			t.Fatalf("Failed to get product: %v", err)
		}

		if product == nil {
			t.Fatal("Expected product, got nil")
		}

		if product.Name != "Carrots" {
			t.Errorf("Expected product name 'Carrots', got '%s'", product.Name)
		}

		if category == nil {
			t.Fatal("Expected category, got nil")
		}

		if category.Name != "Vegetables" {
			t.Errorf("Expected category name 'Vegetables', got '%s'", category.Name)
		}
	})

	t.Run("Get non-existing product", func(t *testing.T) {
		product, category, err := dal.GetProductByID(999)
		if err != nil {
			t.Fatalf("Failed to get product: %v", err)
		}

		if product != nil {
			t.Errorf("Expected nil product, got %+v", product)
		}

		if category != nil {
			t.Errorf("Expected nil category, got %+v", category)
		}
	})
}

func TestFarmDAL_GetFarmInfo(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	seedTestData(t, db)

	dal := NewFarmDAL(db)

	t.Run("Get farm info", func(t *testing.T) {
		farm, err := dal.GetFarmInfo()
		if err != nil {
			t.Fatalf("Failed to get farm info: %v", err)
		}

		if farm == nil {
			t.Fatal("Expected farm, got nil")
		}

		if farm.Name != "Green Valley Farm" {
			t.Errorf("Expected farm name 'Green Valley Farm', got '%s'", farm.Name)
		}

		if farm.Established != 1985 {
			t.Errorf("Expected established year 1985, got %d", farm.Established)
		}
	})

	t.Run("Get farm info when empty", func(t *testing.T) {
		db := setupTestDB(t)
		defer db.Close()

		dal := NewFarmDAL(db)
		farm, err := dal.GetFarmInfo()
		if err != nil {
			t.Fatalf("Failed to get farm info: %v", err)
		}

		if farm != nil {
			t.Errorf("Expected nil farm, got %+v", farm)
		}
	})
}
