package componenttype

import (
	"log/slog"
	"net/http"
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
	ctList, err := handler.svc.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ctList)
}

func (handler *ComponentTypeHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		handler.logger.Error("Invalid ComponentType ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ct, err := handler.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ct)
}

func (handler *ComponentTypeHandler) Create(c *gin.Context) {
	var createComponentType CreateComponentType
	err := c.ShouldBindJSON(&createComponentType)
	if err != nil {
		handler.logger.Error("Invalid CreateComponentType request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ct, err := handler.svc.Create(createComponentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, ct)
}

func (handler *ComponentTypeHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		handler.logger.Error("Invalid ComponentType ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var updateComponentType UpdateComponentType
	err = c.ShouldBindJSON(&updateComponentType)
	if err != nil {
		handler.logger.Error("Invalid UpdateComponentType request",
			"error", err,
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ct, err := handler.svc.Update(id, updateComponentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ct)
}

func (handler *ComponentTypeHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		handler.logger.Error("Invalid ComponentType ID",
			"id", c.Param("id"),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = handler.svc.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusAccepted)
}
