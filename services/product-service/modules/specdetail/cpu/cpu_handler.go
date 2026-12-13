package cpu

import (
	"log/slog"
	"product-service/internal/infrastructure/database"

	"github.com/gin-gonic/gin"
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
func (handler *CpuHandler) GetByID(c *gin.Context, id int) (any, error) {
	return handler.svc.GetByID(c.Request.Context(), id)
}
func (handler *CpuHandler) Create(c *gin.Context, id int) (any, error) {
	return nil, nil
}
func (handler *CpuHandler) Update(c *gin.Context, id int) (any, error) {
	return nil, nil
}
func (handler *CpuHandler) Delete(c *gin.Context, id int) error {
	return nil
}
