package cpu

import (
	"context"
	"log/slog"
	"product-service/internal/infrastructure/logger"
)

type CPUService struct {
	repo   *CPURepository
	logger *slog.Logger
}

func NewCPUService(repo *CPURepository, log *slog.Logger) *CPUService {
	return &CPUService{repo: repo, logger: log}
}

func (svc *CPUService) GetByID(ctx context.Context, id int) (CPUSpec, error) {
	log := logger.FromContext(ctx, svc.logger)
	cpu, err := svc.repo.GetByID(ctx, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get CPU Spec",
			"id", id,
			"error", err,
		)
	}

	return cpu, err
}
