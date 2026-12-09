package app

import (
	"log/slog"
	"product-service/internal/infrastructure/database"
	"product-service/modules/catalog"
	"product-service/modules/specattribute"
	"product-service/modules/specdetail"

	"github.com/gin-gonic/gin"
)

// Module is implemented by every business module.
// admin routes are for the Admin Website;
// public routes are for the Customer Website.
type Module interface {
	RegisterRoutes(admin, public *gin.RouterGroup)
}

func NewApp(db *database.DB, log *slog.Logger) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(RequestIDMiddleware(log))
	router.Use(LoggingMiddleware(log))

	modules := []Module{
		catalog.NewModule(db, log),
		specattribute.NewSpecAttributeModule(db, log),
		specdetail.NewSpecDetailModule(db, log),
	}

	publicAPIV1 := router.Group("/api/v1")
	adminAPIV1 := publicAPIV1.Group("/admin")

	for _, m := range modules {
		m.RegisterRoutes(adminAPIV1, publicAPIV1)
	}

	return router
}
