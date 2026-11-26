package model

import (
	"log/slog"
)

type ModelService struct {
	repo   *ModelRepository
	logger *slog.Logger
}

func NewModelService(repo *ModelRepository, log *slog.Logger) *ModelService {
	return &ModelService{repo: repo, logger: log}
}

func (svc *ModelService) GetAll() ([]Model, error) {
	result, err := svc.repo.GetAll()
	if err != nil {
		svc.logger.Error("Failed to get Models",
			"error", err,
		)
	}

	return result, nil
}

func (svc *ModelService) GetByID(id int) (Model, error) {
	result, err := svc.repo.GetByID(id)
	if err != nil {
		svc.logger.Error("Failed to get Model",
			"model_id", id,
			"error", err,
		)
	}

	return result, nil
}

func (svc *ModelService) Create(createModel CreateModel) (Model, error) {
	result, err := svc.repo.Create(createModel)
	if err != nil {
		svc.logger.Error("Failed to create model",
			"model_name", createModel.ModelName,
			"error", err,
		)
		return result, err
	}

	svc.logger.Info("Model created",
		"model_id", result.ID,
		"model_name", result.ModelName,
	)

	return result, nil
}

func (svc *ModelService) Update(id int, updateModel UpdateModel) (Model, error) {
	result, err := svc.repo.Update(id, updateModel)
	if err != nil {
		svc.logger.Error("Failed to update model",
			"model_id", id,
			"error", err,
		)
		return result, err
	}

	svc.logger.Info("Model updated",
		"model_id", id,
	)

	return result, nil
}

func (svc *ModelService) Delete(id int) error {
	err := svc.repo.Delete(id)
	if err != nil {
		svc.logger.Error("Failed to delete model",
			"model_id", id,
			"error", err,
		)
		return err
	}

	svc.logger.Info("Model deleted",
		"model_id", id,
	)

	return nil
}
