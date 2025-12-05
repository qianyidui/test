package dal

import (
	"database/sql"
	"fmt"

	"github.com/example/farm/internal/models"
)

type FarmDAL struct {
	db *sql.DB
}

func NewFarmDAL(db *sql.DB) *FarmDAL {
	return &FarmDAL{db: db}
}

func (d *FarmDAL) GetFarmInfo() (*models.Farm, error) {
	query := `
		SELECT id, name, description, location, established, owner_name, email, phone, created_at, updated_at
		FROM farm
		LIMIT 1
	`

	var farm models.Farm
	err := d.db.QueryRow(query).Scan(
		&farm.ID,
		&farm.Name,
		&farm.Description,
		&farm.Location,
		&farm.Established,
		&farm.OwnerName,
		&farm.Email,
		&farm.Phone,
		&farm.CreatedAt,
		&farm.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query farm info: %w", err)
	}

	return &farm, nil
}
