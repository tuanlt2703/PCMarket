package specattribute

import (
	"log/slog"
	"net/http"
	"product-service/internal/infrastructure/logger"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SpecAttributeHandler struct {
	svc    *SpecAttributeService
	logger *slog.Logger
}

func NewComponentTypeHandler(svc *SpecAttributeService, log *slog.Logger) *SpecAttributeHandler {
	return &SpecAttributeHandler{svc: svc, logger: log}
}

func (handler *SpecAttributeHandler) GetAllType(c *gin.Context) {
	allSpecAttributeList := handler.svc.GetAllType(c.Request.Context())
	c.JSON(http.StatusOK, allSpecAttributeList)
}

func (handler *SpecAttributeHandler) TypeGetAll(c *gin.Context) {
	attribute_type := c.Param("type")

	saList, err := handler.svc.TypeGetAll(c.Request.Context(), attribute_type)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, saList)
}

func (handler *SpecAttributeHandler) TypeGetByID(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	attribute_type := c.Param("type")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid SpecAttribute ID",
			"type", attribute_type,
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sa, err := handler.svc.TypeGetByID(c.Request.Context(), attribute_type, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sa)
}

func (handler *SpecAttributeHandler) TypeCreate(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	var createSpecAttribute CreateSpecAttribute
	err := c.ShouldBindJSON(&createSpecAttribute)
	if err != nil {
		log.ErrorContext(ctx, "Invalid createSpecAttribute request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	attribute_type := c.Param("type")
	newSA, err := handler.svc.TypeCreate(c.Request.Context(), attribute_type, createSpecAttribute)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, newSA)
}

func (handler *SpecAttributeHandler) TypeUpdate(c *gin.Context) {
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

	var updateSpecAttribute UpdateSpecAttribute
	err = c.ShouldBindJSON(&updateSpecAttribute)
	if err != nil {
		log.ErrorContext(ctx, "Invalid UpdateSpecAttribute request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attribute_type := c.Param("type")
	updatedSA, err := handler.svc.TypeUpdate(c.Request.Context(), attribute_type, id, updateSpecAttribute)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updatedSA)
}

func (handler *SpecAttributeHandler) TypeDelete(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid SpecAttribute ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attribute_type := c.Param("type")
	err = handler.svc.TypeDelete(c.Request.Context(), attribute_type, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusAccepted)
}
