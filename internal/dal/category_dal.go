package dal

import (
	"database/sql"
	"fmt"

	"github.com/example/farm/internal/models"
)

type CategoryDAL struct {
	db *sql.DB
}

func NewCategoryDAL(db *sql.DB) *CategoryDAL {
	return &CategoryDAL{db: db}
}

func (d *CategoryDAL) GetAllCategories(includeProductCount bool) ([]models.Category, error) {
	var query string
	if includeProductCount {
		query = `
			SELECT c.id, c.name, c.description, c.created_at, c.updated_at, 
			       COUNT(p.id) as product_count
			FROM categories c
			LEFT JOIN products p ON c.id = p.category_id
			GROUP BY c.id, c.name, c.description, c.created_at, c.updated_at
			ORDER BY c.name
		`
	} else {
		query = `
			SELECT id, name, description, created_at, updated_at, 0 as product_count
			FROM categories
			ORDER BY name
		`
	}

	rows, err := d.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories: %w", err)
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var cat models.Category
		err := rows.Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt, &cat.UpdatedAt, &cat.ProductCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		categories = append(categories, cat)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating categories: %w", err)
	}

	return categories, nil
}

func (d *CategoryDAL) GetCategoryByID(id int) (*models.Category, error) {
	query := `
		SELECT id, name, description, created_at, updated_at
		FROM categories
		WHERE id = ?
	`

	var cat models.Category
	err := d.db.QueryRow(query, id).Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt, &cat.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query category: %w", err)
	}

	return &cat, nil
}
