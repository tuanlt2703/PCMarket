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

	mdList, err := svc.repo.GetAll(ctx)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get All Models",
			"error", err,
		)
	}

	return mdList, nil
}

func (svc *ModelService) GetByID(ctx context.Context, id int) (Model, error) {
	log := logger.FromContext(ctx, svc.logger)

	md, err := svc.repo.GetByID(ctx, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get Model",
			"model_id", id,
			"error", err,
		)
	}

	return md, nil
}

func (svc *ModelService) Create(ctx context.Context, createModel CreateModel) (Model, error) {
	log := logger.FromContext(ctx, svc.logger)

	newMD, err := svc.repo.Create(ctx, createModel)
	if err != nil {
		log.ErrorContext(ctx, "Failed to create model",
			"model_name", createModel.ModelName,
			"error", err,
		)
		return newMD, err
	}

	log.InfoContext(ctx, "Model created",
		"model_id", newMD.ID,
		"model_name", newMD.ModelName,
	)

	return newMD, nil
}

func (svc *ModelService) Update(ctx context.Context, id int, updateModel UpdateModel) (Model, error) {
	log := logger.FromContext(ctx, svc.logger)

	updatedMD, err := svc.repo.Update(ctx, id, updateModel)
	if err != nil {
		log.ErrorContext(ctx, "Failed to update model",
			"model_id", id,
			"error", err,
		)
		return updatedMD, err
	}

	log.InfoContext(ctx, "Model updated",
		"model_id", id,
	)

	return updatedMD, nil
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
