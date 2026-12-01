package componenttype

import (
	"context"
	"log/slog"
	"product-service/internal/infrastructure/logger"
)

type ComponentTypeService struct {
	repo   *ComponentTypeRepository
	logger *slog.Logger
}

func NewComponentTypeService(repo *ComponentTypeRepository, log *slog.Logger) *ComponentTypeService {
	return &ComponentTypeService{repo: repo, logger: log}
}

func (svc *ComponentTypeService) GetAll(ctx context.Context) ([]ComponentType, error) {
	log := logger.FromContext(ctx, svc.logger)
	result, err := svc.repo.GetAll()
	if err != nil {
		log.ErrorContext(ctx, "Failed to get ComponentTypes",
			"error", err,
		)
	}

	return result, nil
}

func (svc *ComponentTypeService) GetByID(ctx context.Context, id int) (ComponentType, error) {
	log := logger.FromContext(ctx, svc.logger)
	result, err := svc.repo.GetByID(id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get ComponentType",
			"id", id,
			"error", err,
		)
	}

	return result, nil
}

func (svc *ComponentTypeService) Create(ctx context.Context, createComponentType CreateComponentType) (ComponentType, error) {
	log := logger.FromContext(ctx, svc.logger)
	result, err := svc.repo.Create(createComponentType)
	if err != nil {
		log.ErrorContext(ctx, "Failed to create ComponentType",
			"name", createComponentType.Name,
			"error", err,
		)
		return result, err
	}

	svc.logger.Info("ComponentType created",
		"id", result.ID,
		"name", result.Name,
	)

	return result, nil
}

func (svc *ComponentTypeService) Update(ctx context.Context, id int, updateComponentType UpdateComponentType) (ComponentType, error) {
	log := logger.FromContext(ctx, svc.logger)
	result, err := svc.repo.Update(id, updateComponentType)
	if err != nil {
		log.ErrorContext(ctx, "Failed to update ComponentType",
			"id", id,
			"error", err,
		)
		return result, err
	}

	svc.logger.Info("ComponentType updated",
		"id", id,
	)

	return result, nil
}

func (svc *ComponentTypeService) Delete(ctx context.Context, id int) error {
	log := logger.FromContext(ctx, svc.logger)
	err := svc.repo.Delete(id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to delete ComponentType",
			"id", id,
			"error", err,
		)
		return err
	}

	svc.logger.Info("ComponentType deleted",
		"id", id,
	)

	return nil
}
