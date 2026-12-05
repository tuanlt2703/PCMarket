package componenttype

import (
	"context"
	"fmt"
	"log/slog"
	"product-service/internal/infrastructure/database"

	"github.com/jackc/pgx/v5"
)

type ComponentTypeRepository struct {
	db     *database.DB
	logger *slog.Logger
}

func NewComponentTypeRepository(db *database.DB, log *slog.Logger) *ComponentTypeRepository {
	return &ComponentTypeRepository{db: db, logger: log}
}

// A helper function to parse a component_types row to ComponentType struct
func parseComponentType(row pgx.Row) (ComponentType, error) {
	var ct ComponentType
	err := row.Scan(&ct.ID, &ct.Name, &ct.Description, &ct.IsActive, &ct.CreatedAt, &ct.UpdatedAt)
	return ct, err
}

func (repo *ComponentTypeRepository) GetAll(ctx context.Context) ([]ComponentType, error) {
	query := "select * from component_types order by name"

	rows, err := repo.db.Conn().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ctList []ComponentType
	for rows.Next() {
		ct, err := parseComponentType(rows)
		if err != nil {
			return nil, err
		}
		ctList = append(ctList, ct)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ctList, nil
}

func (repo *ComponentTypeRepository) GetByID(ctx context.Context, id int) (ComponentType, error) {
	query := "select * from component_types where id = $1"

	row := repo.db.Conn().QueryRow(ctx, query, id)

	ct, err := parseComponentType(row)
	if err != nil {
		return ComponentType{}, err
	}
	return ct, nil
}

func (repo *ComponentTypeRepository) Create(ctx context.Context, createComponentType CreateComponentType) (ComponentType, error) {
	query := `insert into component_types (name, description, is_active)
	          values ($1, $2, coalesce($3, true)) returning *`

	row := repo.db.Conn().QueryRow(ctx, query,
		createComponentType.Name,
		createComponentType.Description,
		createComponentType.IsActive)

	ct, err := parseComponentType(row)
	if err != nil {
		return ComponentType{}, err
	}
	return ct, nil
}

func (repo *ComponentTypeRepository) Update(ctx context.Context, id int, updateComponentType UpdateComponentType) (ComponentType, error) {
	query := `update component_types
	             set description = coalesce($1, description),
			         is_active = coalesce($2, is_active)
	           where id = $3 
			   returning *`

	row := repo.db.Conn().QueryRow(ctx, query,
		updateComponentType.Description,
		updateComponentType.IsActive,
		id)

	ct, err := parseComponentType(row)
	if err != nil {
		return ComponentType{}, err
	}
	return ct, nil
}

func (repo *ComponentTypeRepository) Delete(ctx context.Context, id int) error {
	query := `delete from component_types where id = $1`

	result, err := repo.db.Conn().Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("Not found any row matches id %v", id)
	}

	return nil
}
