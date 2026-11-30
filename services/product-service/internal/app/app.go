package app

import (
	"log/slog"
	"product-service/internal/infrastructure/database"
	"product-service/modules/catalog"

	"github.com/gin-gonic/gin"
)

func NewApp(db *database.DB, log *slog.Logger) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(RequestIDMiddleware(log))
	router.Use(LoggingMiddleware(log))

	publicAPIV1 := router.Group("/api/v1")
	adminAPIV1 := publicAPIV1.Group("/admin")

	catalogModule := catalog.NewModule(db, log)
	catalogModule.RegisterRoutes(adminAPIV1, publicAPIV1)

	return router
}
