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
	ctList, err := svc.repo.GetAll(ctx)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get all ComponentTypes",
			"error", err,
		)
	}

	return ctList, nil
}

func (svc *ComponentTypeService) GetByID(ctx context.Context, id int) (ComponentType, error) {
	log := logger.FromContext(ctx, svc.logger)
	ct, err := svc.repo.GetByID(ctx, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get specific ComponentType",
			"id", id,
			"error", err,
		)
	}

	return ct, nil
}

func (svc *ComponentTypeService) Create(ctx context.Context, createComponentType CreateComponentType) (ComponentType, error) {
	log := logger.FromContext(ctx, svc.logger)
	newCT, err := svc.repo.Create(ctx, createComponentType)
	if err != nil {
		log.ErrorContext(ctx, "Failed to create new ComponentType",
			"name", createComponentType.Name,
			"error", err,
		)
		return newCT, err
	}

	svc.logger.Info("New ComponentType created",
		"id", newCT.ID,
		"name", newCT.Name,
	)

	return newCT, nil
}

func (svc *ComponentTypeService) Update(ctx context.Context, id int, updateComponentType UpdateComponentType) (ComponentType, error) {
	log := logger.FromContext(ctx, svc.logger)
	updatedCT, err := svc.repo.Update(ctx, id, updateComponentType)
	if err != nil {
		log.ErrorContext(ctx, "Failed to update ComponentType",
			"id", id,
			"error", err,
		)
		return updatedCT, err
	}

	svc.logger.Info("ComponentType updated",
		"id", id,
	)

	return updatedCT, nil
}

func (svc *ComponentTypeService) Delete(ctx context.Context, id int) error {
	log := logger.FromContext(ctx, svc.logger)
	err := svc.repo.Delete(ctx, id)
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
