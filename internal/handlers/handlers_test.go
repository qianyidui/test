package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/example/farm/internal/dal"
	"github.com/example/farm/internal/dto"
	"github.com/go-chi/chi/v5"
	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:handlers_test_%d?mode=memory&cache=shared", time.Now().UnixNano())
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

func TestGetCategories(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	seedTestData(t, db)

	categoryDAL := dal.NewCategoryDAL(db)
	productDAL := dal.NewProductDAL(db)
	farmDAL := dal.NewFarmDAL(db)
	handler := NewAPIHandler(categoryDAL, productDAL, farmDAL)

	tests := []struct {
		name           string
		query          string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "Get categories without count",
			query:          "",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "Get categories with count",
			query:          "?includeCount=true",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/categories"+tt.query, nil)
			rr := httptest.NewRecorder()

			handler.GetCategories(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			var categories []dto.CategoryResponse
			if err := json.NewDecoder(rr.Body).Decode(&categories); err != nil {
				t.Fatalf("Failed to decode response: %v", err)
			}

			if len(categories) != tt.expectedCount {
				t.Errorf("Expected %d categories, got %d", tt.expectedCount, len(categories))
			}
		})
	}
}

func TestGetProducts(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	seedTestData(t, db)

	categoryDAL := dal.NewCategoryDAL(db)
	productDAL := dal.NewProductDAL(db)
	farmDAL := dal.NewFarmDAL(db)
	handler := NewAPIHandler(categoryDAL, productDAL, farmDAL)

	tests := []struct {
		name           string
		query          string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "Get all products",
			query:          "",
			expectedStatus: http.StatusOK,
			expectedCount:  3,
		},
		{
			name:           "Get products by category",
			query:          "?categoryId=1",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "Get products with pagination",
			query:          "?page=1&pageSize=2",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "Invalid category ID",
			query:          "?categoryId=invalid",
			expectedStatus: http.StatusBadRequest,
			expectedCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/products"+tt.query, nil)
			rr := httptest.NewRecorder()

			handler.GetProducts(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}

				productsInterface, ok := response["products"]
				if !ok {
					t.Fatalf("Response does not contain 'products' key. Response: %v", response)
				}

				products, ok := productsInterface.([]interface{})
				if !ok {
					t.Fatalf("Products is not a slice. Got type: %T, value: %v", productsInterface, productsInterface)
				}

				if len(products) != tt.expectedCount {
					t.Errorf("Expected %d products, got %d", tt.expectedCount, len(products))
				}
			} else {
				t.Logf("Response body: %s", rr.Body.String())
			}
		})
	}
}

func TestGetProductByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	seedTestData(t, db)

	categoryDAL := dal.NewCategoryDAL(db)
	productDAL := dal.NewProductDAL(db)
	farmDAL := dal.NewFarmDAL(db)
	handler := NewAPIHandler(categoryDAL, productDAL, farmDAL)

	tests := []struct {
		name           string
		productID      string
		expectedStatus int
		expectedName   string
	}{
		{
			name:           "Get existing product",
			productID:      "1",
			expectedStatus: http.StatusOK,
			expectedName:   "Carrots",
		},
		{
			name:           "Get non-existing product",
			productID:      "999",
			expectedStatus: http.StatusNotFound,
			expectedName:   "",
		},
		{
			name:           "Invalid product ID",
			productID:      "invalid",
			expectedStatus: http.StatusBadRequest,
			expectedName:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/products/"+tt.productID, nil)
			rr := httptest.NewRecorder()

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.productID)
			ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
			req = req.WithContext(ctx)

			handler.GetProductByID(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var product dto.ProductDetailResponse
				if err := json.NewDecoder(rr.Body).Decode(&product); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}

				if product.Name != tt.expectedName {
					t.Errorf("Expected product name %s, got %s", tt.expectedName, product.Name)
				}
			}
		})
	}
}

func TestGetFarm(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	seedTestData(t, db)

	categoryDAL := dal.NewCategoryDAL(db)
	productDAL := dal.NewProductDAL(db)
	farmDAL := dal.NewFarmDAL(db)
	handler := NewAPIHandler(categoryDAL, productDAL, farmDAL)

	tests := []struct {
		name           string
		expectedStatus int
		expectedName   string
	}{
		{
			name:           "Get farm info",
			expectedStatus: http.StatusOK,
			expectedName:   "Green Valley Farm",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/farm", nil)
			rr := httptest.NewRecorder()

			handler.GetFarm(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var farm dto.FarmResponse
				if err := json.NewDecoder(rr.Body).Decode(&farm); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}

				if farm.Name != tt.expectedName {
					t.Errorf("Expected farm name %s, got %s", tt.expectedName, farm.Name)
				}
			}
		})
	}
}

func TestGetFarmNotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	categoryDAL := dal.NewCategoryDAL(db)
	productDAL := dal.NewProductDAL(db)
	farmDAL := dal.NewFarmDAL(db)
	handler := NewAPIHandler(categoryDAL, productDAL, farmDAL)

	req := httptest.NewRequest(http.MethodGet, "/farm", nil)
	rr := httptest.NewRecorder()

	handler.GetFarm(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestErrorHandling(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		message        string
		expectedStatus int
	}{
		{
			name:           "Bad Request",
			statusCode:     http.StatusBadRequest,
			message:        "invalid parameter",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Not Found",
			statusCode:     http.StatusNotFound,
			message:        "resource not found",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Internal Server Error",
			statusCode:     http.StatusInternalServerError,
			message:        "internal error",
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			respondError(rr, tt.statusCode, tt.message)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			var response map[string]string
			if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
				t.Fatalf("Failed to decode error response: %v", err)
			}

			if response["error"] != tt.message {
				t.Errorf("Expected error message %s, got %s", tt.message, response["error"])
			}
		})
	}
}
