package specattribute

import (
	"context"
	"fmt"
	"log/slog"
	"product-service/internal/infrastructure/database"

	"github.com/jackc/pgx/v5"
)

type SpecAttributeRepository struct {
	db     *database.DB
	logger *slog.Logger
}

func NewSpecAttributeRepository(db *database.DB, log *slog.Logger) *SpecAttributeRepository {
	return &SpecAttributeRepository{db: db, logger: log}
}

// A helper function to parse a spec attribute table's row to SpecAttribute struct
func parseSpecAttribute(row pgx.Row) (SpecAttribute, error) {
	var ct SpecAttribute
	err := row.Scan(&ct.ID, &ct.Name, &ct.Description, &ct.IsActive, &ct.CreatedAt, &ct.UpdatedAt)
	return ct, err
}

func (repo *SpecAttributeRepository) TypeGetAll(ctx context.Context, table_name string) ([]SpecAttribute, error) {
	query := "select * from " + table_name + " order by name"
	rows, err := repo.db.Conn().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var saList []SpecAttribute
	for rows.Next() {
		ct, err := parseSpecAttribute(rows)
		if err != nil {
			return nil, err
		}
		saList = append(saList, ct)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return saList, nil
}

func (repo *SpecAttributeRepository) TypeGetByID(ctx context.Context, table_name string, id int) (SpecAttribute, error) {
	query := "select * from " + table_name + "where id = $1 order by name"
	row := repo.db.Conn().QueryRow(ctx, query, id)

	sa, err := parseSpecAttribute(row)
	if err != nil {
		return SpecAttribute{}, err
	}
	return sa, nil
}

func (repo *SpecAttributeRepository) TypeCreate(ctx context.Context, table_name string, createComponentType CreateSpecAttribute) (SpecAttribute, error) {
	query := `insert into ` + table_name +
		`(name, description, is_active) values ($1, $2, coalesce($3, true)) returning *`

	row := repo.db.Conn().QueryRow(ctx, query,
		createComponentType.Name,
		createComponentType.Description,
		createComponentType.IsActive)

	newSA, err := parseSpecAttribute(row)
	if err != nil {
		return SpecAttribute{}, err
	}
	return newSA, nil
}

func (repo *SpecAttributeRepository) TypeUpdate(ctx context.Context, table_name string, id int, updateSpecAttribute UpdateSpecAttribute) (SpecAttribute, error) {
	query := `update ` + table_name +
		`set description = coalesce($1, description),
		     is_active = coalesce($2, is_active)
	   where id = $3 
	   returning *`

	row := repo.db.Conn().QueryRow(ctx, query,
		updateSpecAttribute.Description,
		updateSpecAttribute.IsActive,
		id)

	updatedSA, err := parseSpecAttribute(row)
	if err != nil {
		return SpecAttribute{}, err
	}
	return updatedSA, nil
}
func (repo *SpecAttributeRepository) TypeDelete(ctx context.Context, table_name string, id int) error {
	query := "delete from " + table_name + " where id = $1"

	result, err := repo.db.Conn().Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("Not found any row matches id %v", id)
	}

	return nil
}
