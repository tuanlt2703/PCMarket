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

func (svc *CPUService) Create(ctx context.Context, id int, createCPUSpec PatchCPUSpec) (CPUSpec, error) {
	log := logger.FromContext(ctx, svc.logger)

	newSpec, err := svc.repo.Create(ctx, id, createCPUSpec)
	if err != nil {
		log.ErrorContext(ctx, "Failed to create CPU Spec",
			"model_id", id,
			"error", err,
		)
		return newSpec, err
	}

	log.InfoContext(ctx, "CPU Spec created",
		"model_id", newSpec.ModelID,
		"model_name", newSpec.ModelName,
	)

	return newSpec, nil
}

func (svc *CPUService) Update(ctx context.Context, id int, updateCPUSpec PatchCPUSpec) (CPUSpec, error) {
	log := logger.FromContext(ctx, svc.logger)

	newSpec, err := svc.repo.Update(ctx, id, updateCPUSpec)
	if err != nil {
		log.ErrorContext(ctx, "Failed to update CPU Spec",
			"model_id", id,
			"error", err,
		)
		return newSpec, err
	}

	log.InfoContext(ctx, "CPU Spec updated",
		"model_id", newSpec.ModelID,
		"model_name", newSpec.ModelName,
	)

	return newSpec, nil
}

func (svc *CPUService) Delete(ctx context.Context, id int) error {
	log := logger.FromContext(ctx, svc.logger)

	err := svc.repo.Delete(ctx, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to delete CPU Spec",
			"model_id", id,
			"error", err,
		)
		return err
	}

	log.InfoContext(ctx, "CPU Spec delete",
		"model_id", id,
	)

	return nil
}
