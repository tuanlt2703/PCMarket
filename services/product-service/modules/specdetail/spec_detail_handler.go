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

func (handler *SpecDetailHandler) findRegistryComponent(c *gin.Context) (ComponentHandler, int, error) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid Model ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return nil, 0, err
	}

	comp_name, err := handler.svc.GetModelComponentName(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return nil, 0, err
	}

	compHandler, err := handler.compRegistry.GetRegistry(comp_name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return nil, 0, err
	}

	return compHandler, id, nil
}

func (handler *SpecDetailHandler) Get(c *gin.Context) {
	compHandler, id, err := handler.findRegistryComponent(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	spec, err := compHandler.GetByID(c, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, spec)
}

func (handler *SpecDetailHandler) Create(c *gin.Context) {
	compHandler, id, err := handler.findRegistryComponent(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newSpec, err := compHandler.Create(c, id)
	if err != nil {
		return
	}

	c.JSON(http.StatusCreated, newSpec)
}

func (handler *SpecDetailHandler) Update(c *gin.Context) {
	compHandler, id, err := handler.findRegistryComponent(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updateSpec, err := compHandler.Update(c, id)
	if err != nil {
		return
	}

	c.JSON(http.StatusCreated, updateSpec)
}

func (handler *SpecDetailHandler) Delete(c *gin.Context) {
	compHandler, id, err := handler.findRegistryComponent(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = compHandler.Delete(c, id)
	if err != nil {
		return
	}

	c.Status(http.StatusAccepted)
}
