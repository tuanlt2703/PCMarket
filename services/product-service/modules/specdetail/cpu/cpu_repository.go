package cpu

import (
	"context"
	"log/slog"
	"product-service/internal/infrastructure/database"
)

type CPURepository struct {
	db     *database.DB
	logger *slog.Logger
}

func NewCPURepository(db *database.DB, log *slog.Logger) *CPURepository {
	return &CPURepository{db: db, logger: log}
}

func (repo *CPURepository) TypeGetByID(ctx context.Context, id int) (SpecAttribute, error) {
	query := "select * from " + table_name + "where id = $1 order by name"
	row := repo.db.Conn().QueryRow(ctx, query, id)

	sa, err := parseSpecAttribute(row)
	if err != nil {
		return SpecAttribute{}, err
	}
	return sa, nil
}
