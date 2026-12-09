package cpu

import (
	"context"
	"log/slog"
	"product-service/internal/infrastructure/database"

	"github.com/jackc/pgx/v5"
)

type CPURepository struct {
	db     *database.DB
	logger *slog.Logger
}

func NewCPURepository(db *database.DB, log *slog.Logger) *CPURepository {
	return &CPURepository{db: db, logger: log}
}

// A helper function to parse a CPU detail specification row
func parseCPUSpec(row pgx.Row) (CPUSpec, error) {
	var cpu CPUSpec
	err := row.Scan(&cpu.ModelID,
		&cpu.Manufacturer.ID, &cpu.Manufacturer.Name,
		&cpu.ModelName, &cpu.Description,
		&cpu.Architecture.ID, &cpu.Architecture.Name,
		&cpu.Series.ID, &cpu.Series.Name,
		&cpu.Socket.ID, &cpu.Socket.Name,
		&cpu.CoreCount, &cpu.ThreadCount,
		&cpu.BaseClockMHz, &cpu.MaxBoostClockMHz,
		&cpu.L1CacheKB, &cpu.L2CacheMB, &cpu.L3CacheMB,
		&cpu.TDPW, &cpu.HasIntegratedGraphics,
		&cpu.IntergratedGPU.ID, &cpu.IntergratedGPU.Name,
		&cpu.MaxMemoryCapacityGB, &cpu.MemoryChannelCount,
		&cpu.PCIE.ID, &cpu.PCIE.Name,
		&cpu.UnlockedMultiplier, &cpu.CoolerIncluded, &cpu.MaxOperatingTemperatureC,
		&cpu.SupportedMemoryTypes, &cpu.SupportedInstructionSets,
		&cpu.CreatedAt, &cpu.UpdatedAt)
	return cpu, err
}

func (repo *CPURepository) GetByID(ctx context.Context, id int) (CPUSpec, error) {
	query := "select * from cpu_spec_detail where model_id = $1"
	row := repo.db.Conn().QueryRow(ctx, query, id)

	cpu, err := parseCPUSpec(row)
	if err != nil {
		return CPUSpec{}, err
	}
	return cpu, nil
}
