package cpu

import (
	"context"
	"log/slog"
	"product-service/internal/infrastructure/database"
)

type CpuHandler struct {
	svc    *CPUService
	logger *slog.Logger
}

func NewComponent(db *database.DB, log *slog.Logger) *CpuHandler {
	return &CpuHandler{
		svc:    NewCPUService(NewCPURepository(db, log), log),
		logger: log,
	}
}

func (handler *CpuHandler) GetComponentName() string {
	return "CPU"
}
func (handler *CpuHandler) GetByID(ctx context.Context, id int) (any, error) {
	return handler.svc.GetByID(ctx, id)
}
func (handler *CpuHandler) Create(ctx context.Context, id int) (any, error) {
	return nil, nil
}
func (handler *CpuHandler) Update(ctx context.Context, id int) (any, error) {
	return nil, nil
}
func (handler *CpuHandler) Delete(ctx context.Context, id int) error {
	return nil
}
