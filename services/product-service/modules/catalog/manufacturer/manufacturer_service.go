package manufacturer

import "log/slog"

type ManufacturerService struct {
	repo   *ManufacturerRepository
	logger *slog.Logger
}

func NewManufacturerService(repo *ManufacturerRepository, log *slog.Logger) *ManufacturerService {
	return &ManufacturerService{repo: repo, logger: log}
}

func (svc *ManufacturerService) GetAll() ([]Manufacturer, error) {
	result, err := svc.repo.GetAll()
	if err != nil {
		svc.logger.Error("Failed to get Manufacturers",
			"error", err,
		)
	}

	return result, nil
}

func (svc *ManufacturerService) GetByID(id int) (Manufacturer, error) {
	result, err := svc.repo.GetByID(id)
	if err != nil {
		svc.logger.Error("Failed to get Manufacturer",
			"id", id,
			"error", err,
		)
	}

	return result, nil
}

func (svc *ManufacturerService) Create(createManufacturer CreateManufacturer) (Manufacturer, error) {
	result, err := svc.repo.Create(createManufacturer)
	if err != nil {
		svc.logger.Error("Failed to create Manufacturer",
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

func (svc *ManufacturerService) Update(id int, updateManufacturer UpdateManufacturer) (Manufacturer, error) {
	result, err := svc.repo.Update(id, updateManufacturer)
	if err != nil {
		svc.logger.Error("Failed to update Manufacturer",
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

func (svc *ManufacturerService) Delete(id int) error {
	err := svc.repo.Delete(id)
	if err != nil {
		svc.logger.Error("Failed to delete Manufacturer",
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
