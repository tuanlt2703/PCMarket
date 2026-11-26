package componenttype

import "log/slog"

type ComponentTypeService struct {
	repo   *ComponentTypeRepository
	logger *slog.Logger
}

func NewComponentTypeService(repo *ComponentTypeRepository, log *slog.Logger) *ComponentTypeService {
	return &ComponentTypeService{repo: repo, logger: log}
}

func (svc *ComponentTypeService) GetAll() ([]ComponentType, error) {
	result, err := svc.repo.GetAll()
	if err != nil {
		svc.logger.Error("Failed to get ComponentTypes",
			"error", err,
		)
	}

	return result, nil
}

func (svc *ComponentTypeService) GetByID(id int) (ComponentType, error) {
	result, err := svc.repo.GetByID(id)
	if err != nil {
		svc.logger.Error("Failed to get ComponentType",
			"id", id,
			"error", err,
		)
	}

	return result, nil
}

func (svc *ComponentTypeService) Create(createComponentType CreateComponentType) (ComponentType, error) {
	result, err := svc.repo.Create(createComponentType)
	if err != nil {
		svc.logger.Error("Failed to create ComponentType",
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

func (svc *ComponentTypeService) Update(id int, updateComponentType UpdateComponentType) (ComponentType, error) {
	result, err := svc.repo.Update(id, updateComponentType)
	if err != nil {
		svc.logger.Error("Failed to update ComponentType",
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

func (svc *ComponentTypeService) Delete(id int) error {
	err := svc.repo.Delete(id)
	if err != nil {
		svc.logger.Error("Failed to delete ComponentType",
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
