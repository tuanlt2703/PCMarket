package model

import (
	"context"
	"log/slog"
	"product-service/internal/infrastructure/logger"
)

type ModelService struct {
	repo   *ModelRepository
	logger *slog.Logger
}

func NewModelService(repo *ModelRepository, log *slog.Logger) *ModelService {
	return &ModelService{repo: repo, logger: log}
}

func (svc *ModelService) GetAll(ctx context.Context) ([]Model, error) {
	log := logger.FromContext(ctx, svc.logger)

	result, err := svc.repo.GetAll(ctx)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get Models",
			"error", err,
		)
	}

	return result, nil
}

func (svc *ModelService) GetByID(ctx context.Context, id int) (Model, error) {
	log := logger.FromContext(ctx, svc.logger)

	result, err := svc.repo.GetByID(ctx, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get Model",
			"model_id", id,
			"error", err,
		)
	}

	return result, nil
}

func (svc *ModelService) Create(ctx context.Context, createModel CreateModel) (Model, error) {
	log := logger.FromContext(ctx, svc.logger)

	result, err := svc.repo.Create(ctx, createModel)
	if err != nil {
		log.ErrorContext(ctx, "Failed to create model",
			"model_name", createModel.ModelName,
			"error", err,
		)
		return result, err
	}

	log.InfoContext(ctx, "Model created",
		"model_id", result.ID,
		"model_name", result.ModelName,
	)

	return result, nil
}

func (svc *ModelService) Update(ctx context.Context, id int, updateModel UpdateModel) (Model, error) {
	log := logger.FromContext(ctx, svc.logger)

	result, err := svc.repo.Update(ctx, id, updateModel)
	if err != nil {
		log.ErrorContext(ctx, "Failed to update model",
			"model_id", id,
			"error", err,
		)
		return result, err
	}

	log.InfoContext(ctx, "Model updated",
		"model_id", id,
	)

	return result, nil
}

func (svc *ModelService) Delete(ctx context.Context, id int) error {
	log := logger.FromContext(ctx, svc.logger)

	err := svc.repo.Delete(ctx, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to delete model",
			"model_id", id,
			"error", err,
		)
		return err
	}

	log.InfoContext(ctx, "Model deleted",
		"model_id", id,
	)

	return nil
}
