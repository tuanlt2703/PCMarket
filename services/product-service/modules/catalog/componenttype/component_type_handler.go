package componenttype

import (
	"log/slog"
	"net/http"
	"product-service/internal/infrastructure/logger"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ComponentTypeHandler struct {
	svc    *ComponentTypeService
	logger *slog.Logger
}

func NewComponentTypeHandler(svc *ComponentTypeService, log *slog.Logger) *ComponentTypeHandler {
	return &ComponentTypeHandler{svc: svc, logger: log}
}

func (handler *ComponentTypeHandler) GetAll(c *gin.Context) {
	ctList, err := handler.svc.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ctList)
}

func (handler *ComponentTypeHandler) GetByID(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid ComponentType ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ct, err := handler.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ct)
}

func (handler *ComponentTypeHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	var createComponentType CreateComponentType
	err := c.ShouldBindJSON(&createComponentType)
	if err != nil {
		log.ErrorContext(ctx, "Invalid CreateComponentType request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ct, err := handler.svc.Create(c.Request.Context(), createComponentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, ct)
}

func (handler *ComponentTypeHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid ComponentType ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var updateComponentType UpdateComponentType
	err = c.ShouldBindJSON(&updateComponentType)
	if err != nil {
		log.ErrorContext(ctx, "Invalid UpdateComponentType request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ct, err := handler.svc.Update(c.Request.Context(), id, updateComponentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ct)
}

func (handler *ComponentTypeHandler) Delete(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid ComponentType ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = handler.svc.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusAccepted)
}
