package specdetail

import (
	"context"
	"log/slog"
	"product-service/internal/infrastructure/database"
)

type SpecDetailRepository struct {
	db     *database.DB
	logger *slog.Logger
}

func NewSpecDetailRepository(db *database.DB, log *slog.Logger) *SpecDetailRepository {
	return &SpecDetailRepository{db: db, logger: log}
}

func (repo *SpecDetailRepository) GetModelComponentName(ctx context.Context, id int) (string, error) {
	var comp_name string
	query := `select component_type_name from model_detail where id = $1`

	if err := repo.db.Conn().QueryRow(ctx, query, id).Scan(&comp_name); err != nil {
		return "", err
	}

	return comp_name, nil
}
