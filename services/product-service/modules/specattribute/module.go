package specattribute

import (
	"log/slog"
	"product-service/internal/infrastructure/database"

	"github.com/gin-gonic/gin"
)

type SpecAttributeModule struct {
	saHandler *SpecAttributeHandler
}

func NewSpecAttributeModule(db *database.DB, log *slog.Logger) *SpecAttributeModule {
	saRepo := NewSpecAttributeRepository(db, log)
	saSvc := NewSpecAttributeService(saRepo, log)

	return &SpecAttributeModule{
		saHandler: NewSpecAttributeHandler(saSvc, log),
	}
}

func (sa *SpecAttributeModule) RegisterRoutes(admin, public *gin.RouterGroup) {
	admin.GET("/lookups", sa.saHandler.GetAllType)
	saLookUp := admin.Group("/lookups/:type")
	saLookUp.GET("", sa.saHandler.TypeGetAll)
	saLookUp.GET("/:id", sa.saHandler.TypeGetByID)
	saLookUp.POST("", sa.saHandler.TypeCreate)
	saLookUp.PUT("/:id", sa.saHandler.TypeUpdate)
	saLookUp.DELETE("/:id", sa.saHandler.TypeDelete)
}
