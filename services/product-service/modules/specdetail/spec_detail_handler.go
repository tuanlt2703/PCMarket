package specdetail

import (
	"log/slog"
	"net/http"
	"product-service/internal/infrastructure/logger"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SpecDetailHandler struct {
	svc          *SpecDetailService
	logger       *slog.Logger
	compRegistry *CompRegistry
}

func NewSpecDetailHandler(svc *SpecDetailService, log *slog.Logger, registry *CompRegistry) *SpecDetailHandler {
	return &SpecDetailHandler{svc: svc, logger: log, compRegistry: registry}
}

func (handler *SpecDetailHandler) Get(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid Model ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comp_name, err := handler.svc.GetModelComponentName(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	compHandler, err := handler.compRegistry.GetRegistry(comp_name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	spec, err := compHandler.GetByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, spec)
}

func (handler *SpecDetailHandler) Create(c *gin.Context) {

}

func (handler *SpecDetailHandler) Update(c *gin.Context) {

}

func (handler *SpecDetailHandler) Delete(c *gin.Context) {

}
