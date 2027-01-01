package customer

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	custhttp "github.com/ORG/management-wifi-backend/internal/modules/customer/delivery/http"
	"github.com/ORG/management-wifi-backend/internal/modules/customer/repository"
	"github.com/ORG/management-wifi-backend/internal/modules/customer/usecase"
	"github.com/ORG/management-wifi-backend/internal/platform/eventbus"
)

type Module struct {
	handler *custhttp.Handler
}

func New(db *gorm.DB, bus *eventbus.Bus) *Module {
	svc := usecase.NewService(repository.NewPostgresRepo(db), bus)
	return &Module{handler: custhttp.NewHandler(svc)}
}

// RegisterRoutes: satu-satunya tempat route modul ini didaftarkan.
func (m *Module) RegisterRoutes(r *gin.RouterGroup) {
	g := r.Group("/customers")
	g.POST("", m.handler.Create)
}
