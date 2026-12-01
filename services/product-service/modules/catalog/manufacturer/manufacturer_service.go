package manufacturer

import (
	"context"
	"log/slog"
	"product-service/internal/infrastructure/logger"
)

type ManufacturerService struct {
	repo   *ManufacturerRepository
	logger *slog.Logger
}

func NewManufacturerService(repo *ManufacturerRepository, log *slog.Logger) *ManufacturerService {
	return &ManufacturerService{repo: repo, logger: log}
}

func (svc *ManufacturerService) GetAll(ctx context.Context) ([]Manufacturer, error) {
	log := logger.FromContext(ctx, svc.logger)
	result, err := svc.repo.GetAll()
	if err != nil {
		log.ErrorContext(ctx, "Failed to get Manufacturers",
			"error", err,
		)
	}

	return result, nil
}

func (svc *ManufacturerService) GetByID(ctx context.Context, id int) (Manufacturer, error) {
	log := logger.FromContext(ctx, svc.logger)
	result, err := svc.repo.GetByID(id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get Manufacturer",
			"id", id,
			"error", err,
		)
	}

	return result, nil
}

func (svc *ManufacturerService) Create(ctx context.Context, createManufacturer CreateManufacturer) (Manufacturer, error) {
	log := logger.FromContext(ctx, svc.logger)
	result, err := svc.repo.Create(createManufacturer)
	if err != nil {
		log.ErrorContext(ctx, "Failed to create Manufacturer",
			"name", createManufacturer.Name,
			"error", err,
		)
		return result, err
	}

	svc.logger.Info("Model created",
		"id", result.ID,
		"name", result.Name,
	)

	return result, nil
}

func (svc *ManufacturerService) Update(ctx context.Context, id int, updateManufacturer UpdateManufacturer) (Manufacturer, error) {
	log := logger.FromContext(ctx, svc.logger)
	result, err := svc.repo.Update(id, updateManufacturer)
	if err != nil {
		log.ErrorContext(ctx, "Failed to update Manufacturer",
			"id", id,
			"error", err,
		)
		return result, err
	}

	svc.logger.Info("Manufacturer updated",
		"id", id,
	)

	return result, nil
}

func (svc *ManufacturerService) Delete(ctx context.Context, id int) error {
	log := logger.FromContext(ctx, svc.logger)
	err := svc.repo.Delete(id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to delete Manufacturer",
			"id", id,
			"error", err,
		)
		return err
	}

	svc.logger.Info("Manufacturer deleted",
		"id", id,
	)

	return nil
}
