package specattribute

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"product-service/internal/infrastructure/logger"
	"slices"
)

var attribute_tables = map[string]string{
	// Shared across component types".
	"cpu-sockets":                "cpu_sockets",
	"memory-types":               "memory_types",
	"pcie-generations":           "pcie_generations",
	"motherboard-form-factors":   "motherboard_form_factors",
	"display-connector-types":    "display_connector_types",
	"power-connector-types":      "power_connector_types",
	"electrical-connector-types": "electrical_connector_types",
	"product-colors":             "product_colors",
	"lighting-types":             "lighting_types",
	"io-port-types":              "io_port_types",
	"usb-port-types":             "usb_port_types",
	"fan-sizes":                  "fan_sizes",
	"radiator-sizes":             "radiator_sizes",
	"fan-bearing-types":          "fan_bearing_types",
	"wireless-standards":         "wireless_standards",
	"bluetooth-versions":         "bluetooth_versions",
	"encryption-standards":       "encryption_standards",
	"cooling-types":              "cooling_types",
	// CPU
	"cpu-architectures":    "cpu_architectures",
	"cpu-series":           "cpu_series",
	"cpu-instruction-sets": "cpu_instruction_sets",
	// GPU
	"gpu-chipsets":           "gpu_chipsets",
	"gpu-architectures":      "gpu_architectures",
	"vram-types":             "vram_types",
	"graphics-api-versions":  "graphics_api_versions",
	"upscaling-technologies": "upscaling_technologies",
	// Motherboard
	"motherboard-chipsets": "motherboard_chipsets",
	"audio-codecs":         "audio_codecs",
	// RAM
	"memory-module-types":     "memory_module_types",
	"ram-heat-spreader-types": "ram_heat_spreader_types",
	"ram-profile-types":       "ram_profile_types",
	// Storage
	"storage-device-types": "storage_device_types",
	"storage-form-factors": "storage_form_factors",
	"storage-interfaces":   "storage_interfaces",
	"storage-protocols":    "storage_protocols",
	"nand-types":           "nand_types",
	// PSU
	"psu-efficiency-certifications": "psu_efficiency_certifications",
	"psu-standards":                 "psu_standards",
	"psu-form-factors":              "psu_form_factors",
	"psu-modular-types":             "psu_modular_types",
	"psu-protection-types":          "psu_protection_types",
	// Case
	"case-types":           "case_types",
	"case-panel-materials": "case_panel_materials",
	"drive-bay-types":      "drive_bay_types",
}

type SpecAttributeService struct {
	repo   *SpecAttributeRepository
	logger *slog.Logger
}

func NewSpecAttributeService(repo *SpecAttributeRepository, log *slog.Logger) *SpecAttributeService {
	return &SpecAttributeService{repo: repo, logger: log}
}

func (svc *SpecAttributeService) checkTable(attribute_type string) (string, error) {
	table_name, exists := attribute_tables[attribute_type]
	if !exists {
		return "", fmt.Errorf("Unknown attribute type [%s]", attribute_type)
	}

	return table_name, nil
}

func (svc *SpecAttributeService) GetAllType(ctx context.Context) []string {
	return slices.Sorted(maps.Keys(attribute_tables))
}

func (svc *SpecAttributeService) TypeGetAll(ctx context.Context, attribute_type string) ([]SpecAttribute, error) {
	log := logger.FromContext(ctx, svc.logger)

	table_name, err := svc.checkTable(attribute_type)
	if err != nil {
		log.ErrorContext(ctx, "Attribute Type not found",
			"error", err,
		)
	}

	saList, err := svc.repo.TypeGetAll(ctx, table_name)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get all SpecAttributes",
			"error", err,
		)
	}

	return saList, nil
}

func (svc *SpecAttributeService) TypeGetByID(ctx context.Context, attribute_type string, id int) (SpecAttribute, error) {
	log := logger.FromContext(ctx, svc.logger)

	table_name, err := svc.checkTable(attribute_type)
	if err != nil {
		log.ErrorContext(ctx, "Attribute Type not found",
			"error", err,
		)
	}

	sa, err := svc.repo.TypeGetByID(ctx, table_name, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to get all SpecAttributes",
			"error", err,
		)
	}

	return sa, err
}

func (svc *SpecAttributeService) TypeCreate(ctx context.Context, attribute_type string, createSpecAttribute CreateSpecAttribute) (SpecAttribute, error) {
	log := logger.FromContext(ctx, svc.logger)

	table_name, err := svc.checkTable(attribute_type)
	if err != nil {
		log.ErrorContext(ctx, "Attribute Type not found",
			"error", err,
		)
	}

	newSA, err := svc.repo.TypeCreate(ctx, table_name, createSpecAttribute)
	if err != nil {
		log.ErrorContext(ctx, "Failed to create SpecAttribute",
			"name", createSpecAttribute.Name,
			"error", err,
		)
		return newSA, err
	}

	svc.logger.Info("SpecAttribute created",
		"id", newSA.ID,
		"name", newSA.Name,
	)

	return newSA, nil
}

func (svc *SpecAttributeService) TypeUpdate(ctx context.Context, attribute_type string, id int, updateSpecAttribute UpdateSpecAttribute) (SpecAttribute, error) {
	log := logger.FromContext(ctx, svc.logger)

	table_name, err := svc.checkTable(attribute_type)
	if err != nil {
		log.ErrorContext(ctx, "Attribute Type not found",
			"error", err,
		)
	}

	updatedSA, err := svc.repo.TypeUpdate(ctx, table_name, id, updateSpecAttribute)
	if err != nil {
		log.ErrorContext(ctx, "Failed to update SpecAttribute",
			"id", id,
			"error", err,
		)
		return updatedSA, err
	}

	svc.logger.Info("SpecAttribute updated",
		"id", id,
	)

	return updatedSA, nil
}
func (svc *SpecAttributeService) TypeDelete(ctx context.Context, attribute_type string, id int) error {
	log := logger.FromContext(ctx, svc.logger)

	table_name, err := svc.checkTable(attribute_type)
	if err != nil {
		log.ErrorContext(ctx, "Attribute Type not found",
			"error", err,
		)
	}

	err = svc.repo.TypeDelete(ctx, table_name, id)
	if err != nil {
		log.ErrorContext(ctx, "Failed to delete SpecAttribute",
			"id", id,
			"error", err,
		)
		return err
	}

	svc.logger.Info("SpecAttribute deleted",
		"id", id,
	)

	return nil
}
