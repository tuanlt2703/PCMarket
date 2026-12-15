package cpu

import (
	"log/slog"
	"net/http"
	"product-service/internal/infrastructure/database"
	"product-service/internal/infrastructure/logger"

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
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	var createCPUSpec PatchCPUSpec
	err := c.ShouldBindJSON(&createCPUSpec)
	if err != nil {
		log.ErrorContext(ctx, "Invalid PatchCPUSpec request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return nil, err
	}

	newSpec, err := handler.svc.Create(ctx, id, createCPUSpec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return nil, err
	}

	return newSpec, nil
}

func (handler *CpuHandler) Update(c *gin.Context, id int) (any, error) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	var updateCPUSpec PatchCPUSpec
	err := c.ShouldBindJSON(&updateCPUSpec)
	if err != nil {
		log.ErrorContext(ctx, "Invalid PatchCPUSpec request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return nil, err
	}

	updateSpec, err := handler.svc.Update(ctx, id, updateCPUSpec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return nil, err
	}

	return updateSpec, nil
}

func (handler *CpuHandler) Delete(c *gin.Context, id int) error {
	err := handler.svc.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return err
	}

	return nil
}
