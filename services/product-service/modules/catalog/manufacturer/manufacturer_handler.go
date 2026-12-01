package manufacturer

import (
	"log/slog"
	"net/http"
	"product-service/internal/infrastructure/logger"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ManufacturerHandler struct {
	svc    *ManufacturerService
	logger *slog.Logger
}

func NewManufacturerHandler(svc *ManufacturerService, log *slog.Logger) *ManufacturerHandler {
	return &ManufacturerHandler{svc: svc, logger: log}
}

func (handler *ManufacturerHandler) GetAll(c *gin.Context) {
	mfList, err := handler.svc.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, mfList)
}

func (handler *ManufacturerHandler) GetByID(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid Manufacturer ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mf, err := handler.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, mf)
}

func (handler *ManufacturerHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	var createManufacturer CreateManufacturer
	err := c.ShouldBindJSON(&createManufacturer)
	if err != nil {
		log.ErrorContext(ctx, "Invalid CreateManufacturer request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mf, err := handler.svc.Create(c.Request.Context(), createManufacturer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, mf)
}

func (handler *ManufacturerHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid Manufacturer ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var updateManufacturer UpdateManufacturer
	err = c.ShouldBindJSON(&updateManufacturer)
	if err != nil {
		log.ErrorContext(ctx, "Invalid UpdateManufacturer request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mf, err := handler.svc.Update(c.Request.Context(), id, updateManufacturer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, mf)
}

func (handler *ManufacturerHandler) Delete(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx, handler.logger)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.ErrorContext(ctx, "Invalid Manufacturer ID",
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
