package dal

import (
	"database/sql"
	"fmt"

	"github.com/example/farm/internal/models"
)

type ProductDAL struct {
	db *sql.DB
}

func NewProductDAL(db *sql.DB) *ProductDAL {
	return &ProductDAL{db: db}
}

func (d *ProductDAL) GetProducts(categoryID, page, pageSize int) ([]models.Product, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	baseQuery := `
		SELECT id, name, description, price, category_id, stock, image_url, created_at, updated_at
		FROM products
	`

	var rows *sql.Rows
	var count int
	var err error

	if categoryID > 0 {
		rows, err = d.db.Query(baseQuery+" WHERE category_id = ? ORDER BY name LIMIT ? OFFSET ?", categoryID, pageSize, offset)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to query products by category: %w", err)
		}

		err = d.db.QueryRow("SELECT COUNT(*) FROM products WHERE category_id = ?", categoryID).Scan(&count)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to count products by category: %w", err)
		}
	} else {
		rows, err = d.db.Query(baseQuery+" ORDER BY name LIMIT ? OFFSET ?", pageSize, offset)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to query products: %w", err)
		}

		err = d.db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to count products: %w", err)
		}
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var product models.Product
		err = rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.CategoryID, &product.Stock, &product.ImageURL, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, product)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating products: %w", err)
	}

	return products, count, nil
}

func (d *ProductDAL) GetProductByID(id int) (*models.Product, *models.Category, error) {
	query := `
		SELECT p.id, p.name, p.description, p.price, p.category_id, p.stock, p.image_url, p.created_at, p.updated_at, c.id, c.name, c.description, c.created_at, c.updated_at
		FROM products p
		JOIN categories c ON p.category_id = c.id
		WHERE p.id = ?
	`

	var product models.Product
	var category models.Category

	err := d.db.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.CategoryID,
		&product.Stock,
		&product.ImageURL,
		&product.CreatedAt,
		&product.UpdatedAt,
		&category.ID,
		&category.Name,
		&category.Description,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query product: %w", err)
	}

	return &product, &category, nil
}
