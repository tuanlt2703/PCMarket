package specdetail

import (
	"context"
	"log/slog"
	"product-service/internal/infrastructure/logger"
)

type SpecDetailService struct {
	repo   *SpecDetailRepository
	logger *slog.Logger
}

func NewSpecDetailService(repo *SpecDetailRepository, log *slog.Logger) *SpecDetailService {
	return &SpecDetailService{repo: repo, logger: log}
}

func (svc *SpecDetailService) GetModelComponentName(ctx context.Context, id int) (string, error) {
	log := logger.FromContext(ctx, svc.logger)

	comp_name, err := svc.repo.GetModelComponentName(ctx, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get model's component name",
			"id", id,
			"error", err,
		)
	}

	return comp_name, err
}
