package manufacturer

import (
	"context"
	"fmt"
	"log/slog"
	"product-service/internal/infrastructure/database"

	"github.com/jackc/pgx/v5"
)

type ManufacturerRepository struct {
	db     *database.DB
	logger *slog.Logger
}

func NewManufacturerRepository(db *database.DB, log *slog.Logger) *ManufacturerRepository {
	return &ManufacturerRepository{db: db, logger: log}
}

// A helper function to parse a manufacturers row to manufacturers struct
func parseManufacturer(row pgx.Row) (Manufacturer, error) {
	var mf Manufacturer
	err := row.Scan(&mf.ID, &mf.Name, &mf.Description, &mf.IsActive, &mf.CreatedAt, &mf.UpdatedAt)
	return mf, err
}

func (repo *ManufacturerRepository) GetAll(ctx context.Context) ([]Manufacturer, error) {
	query := "select * from manufacturers order by name"

	rows, err := repo.db.Conn().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mfList []Manufacturer
	for rows.Next() {
		mt, err := parseManufacturer(rows)
		if err != nil {
			return nil, err
		}
		mfList = append(mfList, mt)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return mfList, nil
}

func (repo *ManufacturerRepository) GetByID(ctx context.Context, id int) (Manufacturer, error) {
	query := "select * from manufacturers where id = $1 order by name"

	row := repo.db.Conn().QueryRow(ctx, query, id)

	mf, err := parseManufacturer(row)
	if err != nil {
		return Manufacturer{}, err
	}
	return mf, nil
}

func (repo *ManufacturerRepository) Create(ctx context.Context, createManufacturer CreateManufacturer) (Manufacturer, error) {
	query := `insert into manufacturers (name, description, is_active)
	          values ($1, $2, coalesce($3, true)) returning *`

	row := repo.db.Conn().QueryRow(ctx, query,
		createManufacturer.Name,
		createManufacturer.Description,
		createManufacturer.IsActive)

	newMF, err := parseManufacturer(row)
	if err != nil {
		return Manufacturer{}, err
	}
	return newMF, nil
}

func (repo *ManufacturerRepository) Update(ctx context.Context, id int, updateManufacturer UpdateManufacturer) (Manufacturer, error) {
	query := `update manufacturers
	             set description = coalesce($1, description),
			         is_active = coalesce($2, is_active)
	           where id = $3
			   returning *`

	row := repo.db.Conn().QueryRow(ctx, query,
		updateManufacturer.Description,
		updateManufacturer.IsActive,
		id)

	updatedMF, err := parseManufacturer(row)
	if err != nil {
		return Manufacturer{}, err
	}
	return updatedMF, nil
}

func (repo *ManufacturerRepository) Delete(ctx context.Context, id int) error {
	query := `delete from manufacturers where id = $1`

	result, err := repo.db.Conn().Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("Not found any row matches id %v", id)
	}

	return nil
}
