package model

import (
	"log/slog"
	"net/http"
	"product-service/internal/infrastructure/logger"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ModelHandler struct {
	svc    *ModelService
	logger *slog.Logger
}

func NewModelHandler(svc *ModelService, log *slog.Logger) *ModelHandler {
	return &ModelHandler{svc: svc, logger: log}
}

func (handler *ModelHandler) GetAll(c *gin.Context) {
	mdList, err := handler.svc.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, mdList)
}

func (handler *ModelHandler) GetByID(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid model ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	md, err := handler.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, md)
}

func (handler *ModelHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	var createModel CreateModel
	err := c.ShouldBindJSON(&createModel)
	if err != nil {
		log.ErrorContext(ctx, "Invalid CreateModel request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	md, err := handler.svc.Create(c.Request.Context(), createModel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, md)
}

func (handler *ModelHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid model ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var updateModel UpdateModel
	err = c.ShouldBindJSON(&updateModel)
	if err != nil {
		log.ErrorContext(ctx, "Invalid UpdateModel request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	md, err := handler.svc.Update(c.Request.Context(), id, updateModel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, md)
}

func (handler *ModelHandler) Delete(c *gin.Context) {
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

	err = handler.svc.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusAccepted)
}
