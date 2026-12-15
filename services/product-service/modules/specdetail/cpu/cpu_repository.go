package cpu

import (
	"context"
	"fmt"
	"log/slog"
	"product-service/internal/infrastructure/database"
	"product-service/internal/infrastructure/logger"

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

func (repo *CPURepository) Create(ctx context.Context, model_id int, createModel PatchCPUSpec) (CPUSpec, error) {
	var newSpec CPUSpec
	err := pgx.BeginFunc(ctx, repo.db.Conn(), func(tx pgx.Tx) error {
		query := `insert into cpu_specs (model_id, architecture_id, cpu_series_id, socket_id, core_count, thread_count,
                                         base_clock_mhz, max_boost_clock_mhz, l1_cache_kb, l2_cache_mb, l3_cache_mb, tdp_w,
                                         has_integrated_graphics, integrated_gpu_chipset_id, max_memory_capacity_gb,
                                         memory_channel_count, pcie_generation_id, unlocked_multiplier, cooler_included,
                                         max_operating_temperature_c)
		                         values ($1, $2, $3, $4, $5, $6, 
								         $7, $8, $9, $10, $11, $12, 
								         $13, $14, $15,
								         $16, $17, $18, $19, 
								         $20)
		                      returning model_id`

		var id int
		err := tx.QueryRow(ctx, query,
			model_id,
			createModel.ArchitectureID,
			createModel.SeriesID,
			createModel.SocketID,
			createModel.CoreCount,
			createModel.ThreadCount,
			createModel.BaseClockMHz,
			createModel.MaxBoostClockMHz,
			createModel.L1CacheKB,
			createModel.L2CacheMB,
			createModel.L3CacheMB,
			createModel.TDPW,
			createModel.HasIntegratedGraphics,
			createModel.IntergratedGPUID,
			createModel.MaxMemoryCapacityGB,
			createModel.MemoryChannelCount,
			createModel.PCIEID,
			createModel.UnlockedMultiplier,
			createModel.CoolerIncluded,
			createModel.MaxOperatingTemperatureC).Scan(&id)
		if err != nil {
			return err
		}

		err = repo.replaceJunctionRows(ctx, tx, id, "cpu_supported_memory_types", "memory_type_id", createModel.SupportedMemoryTypeIDs)
		if err != nil {
			return err
		}

		err = repo.replaceJunctionRows(ctx, tx, id, "cpu_supported_instruction_sets", "instruction_set_id", createModel.SupportedInstructionSetIDs)
		if err != nil {
			return err
		}

		newSpec, err = parseCPUSpec(tx.QueryRow(ctx, `select * from cpu_spec_detail where model_id = $1`, id))
		return err
	})

	if err != nil {
		return CPUSpec{}, err
	}
	return newSpec, nil
}

func (repo *CPURepository) Update(ctx context.Context, model_id int, createModel PatchCPUSpec) (CPUSpec, error) {
	var updateSpec CPUSpec
	err := pgx.BeginFunc(ctx, repo.db.Conn(), func(tx pgx.Tx) error {
		query := `update cpu_specs 
		             set architecture_id = $1,
                         cpu_series_id = $2,
                         socket_id = $3,
                         core_count = $4,
                         thread_count = $5,
                         base_clock_mhz = $6,
                         max_boost_clock_mhz = $7,
                         l1_cache_kb = $8,
                         l2_cache_mb = $9,
                         l3_cache_mb = $10,
                         tdp_w = $11,
                         has_integrated_graphics = $12,
                         integrated_gpu_chipset_id = $13,
                         max_memory_capacity_gb = $14,
                         memory_channel_count = $15,
                         pcie_generation_id = $16,
                         unlocked_multiplier = $17,
                         cooler_included = $18,
                         max_operating_temperature_c = $19
				   where model_id = $20`

		result, err := tx.Exec(ctx, query,
			createModel.ArchitectureID,
			createModel.SeriesID,
			createModel.SocketID,
			createModel.CoreCount,
			createModel.ThreadCount,
			createModel.BaseClockMHz,
			createModel.MaxBoostClockMHz,
			createModel.L1CacheKB,
			createModel.L2CacheMB,
			createModel.L3CacheMB,
			createModel.TDPW,
			createModel.HasIntegratedGraphics,
			createModel.IntergratedGPUID,
			createModel.MaxMemoryCapacityGB,
			createModel.MemoryChannelCount,
			createModel.PCIEID,
			createModel.UnlockedMultiplier,
			createModel.CoolerIncluded,
			createModel.MaxOperatingTemperatureC,
			model_id)
		if err != nil {
			return err
		}

		if result.RowsAffected() == 0 {
			return fmt.Errorf("Not found any row matches id %v", model_id)
		}

		err = repo.replaceJunctionRows(ctx, tx, model_id, "cpu_supported_memory_types", "memory_type_id", createModel.SupportedMemoryTypeIDs)
		if err != nil {
			return err
		}

		err = repo.replaceJunctionRows(ctx, tx, model_id, "cpu_supported_instruction_sets", "instruction_set_id", createModel.SupportedInstructionSetIDs)
		if err != nil {
			return err
		}

		updateSpec, err = parseCPUSpec(tx.QueryRow(ctx, `select * from cpu_spec_detail where model_id = $1`, model_id))
		return err
	})

	if err != nil {
		return CPUSpec{}, err
	}
	return updateSpec, nil
}

func (repo *CPURepository) Delete(ctx context.Context, model_id int) error {
	query := `delete from cpu_specs where model_id = $1`

	result, err := repo.db.Conn().Exec(ctx, query, model_id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("Not found any row matches id %v", model_id)
	}

	return nil
}

func (repo *CPURepository) replaceJunctionRows(ctx context.Context, tx pgx.Tx, modelID int, join_table, join_column string, ids []int64) error {
	log := logger.FromContext(ctx, repo.logger)

	deleteSQL := fmt.Sprintf("DELETE FROM %s WHERE cpu_model_id = $1", join_table)
	if _, err := tx.Exec(ctx, deleteSQL, modelID); err != nil {
		log.ErrorContext(ctx, "Failed to delete old rows from junction table",
			"detele_query", deleteSQL,
		)
		return err
	}

	// unnest turns the id array into rows, so all ids are inserted in one statement.
	insertSQL := fmt.Sprintf(
		"INSERT INTO %s (cpu_model_id, %s) SELECT DISTINCT $1::bigint, u.id FROM unnest($2::bigint[]) AS u(id)",
		join_table, join_column,
	)
	if _, err := tx.Exec(ctx, insertSQL, modelID, ids); err != nil {
		log.ErrorContext(ctx, "Failed to insert new rows into junction table",
			"insert_query", insertSQL,
		)
		return err
	}

	return nil
}
