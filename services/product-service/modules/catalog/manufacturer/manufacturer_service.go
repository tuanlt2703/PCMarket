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
	mfList, err := svc.repo.GetAll(ctx)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get All Manufacturers",
			"error", err,
		)
	}

	return mfList, nil
}

func (svc *ManufacturerService) GetByID(ctx context.Context, id int) (Manufacturer, error) {
	log := logger.FromContext(ctx, svc.logger)
	mf, err := svc.repo.GetByID(ctx, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get Manufacturer",
			"id", id,
			"error", err,
		)
	}

	return mf, nil
}

func (svc *ManufacturerService) Create(ctx context.Context, createManufacturer CreateManufacturer) (Manufacturer, error) {
	log := logger.FromContext(ctx, svc.logger)
	newMF, err := svc.repo.Create(ctx, createManufacturer)
	if err != nil {
		log.ErrorContext(ctx, "Failed to create Manufacturer",
			"name", createManufacturer.Name,
			"error", err,
		)
		return newMF, err
	}

	svc.logger.Info("New Manufacturer created",
		"id", newMF.ID,
		"name", newMF.Name,
	)

	return newMF, nil
}

func (svc *ManufacturerService) Update(ctx context.Context, id int, updateManufacturer UpdateManufacturer) (Manufacturer, error) {
	log := logger.FromContext(ctx, svc.logger)
	updatedMF, err := svc.repo.Update(ctx, id, updateManufacturer)
	if err != nil {
		log.ErrorContext(ctx, "Failed to update Manufacturer",
			"id", id,
			"error", err,
		)
		return updatedMF, err
	}

	svc.logger.Info("Manufacturer updated",
		"id", id,
	)

	return updatedMF, nil
}

func (svc *ManufacturerService) Delete(ctx context.Context, id int) error {
	log := logger.FromContext(ctx, svc.logger)
	err := svc.repo.Delete(ctx, id)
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
