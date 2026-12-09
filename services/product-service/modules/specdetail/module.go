package specdetail

import (
	"log/slog"
	"product-service/internal/infrastructure/database"
	"product-service/modules/specdetail/cpu"

	"github.com/gin-gonic/gin"
)

type SpecDetailModule struct {
	sdHandler *SpecDetailHandler
}

func NewSpecDetailModule(db *database.DB, log *slog.Logger) *SpecDetailModule {
	registry := NewRegistry(
		cpu.NewComponent(db, log),
	)

	sdRepo := NewSpecDetailRepository(db, log)
	sdSvc := NewSpecDetailService(sdRepo, log)

	return &SpecDetailModule{
		sdHandler: NewSpecDetailHandler(sdSvc, log, registry),
	}
}

func (m *SpecDetailModule) RegisterRoutes(admin, _ *gin.RouterGroup) {
	group := admin.Group("/models/:id/specs")
	group.GET("", m.sdHandler.Get)
	group.POST("", m.sdHandler.Create)
	group.PUT("", m.sdHandler.Update)
	group.DELETE("", m.sdHandler.Delete)
}
