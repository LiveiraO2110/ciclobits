package controller

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"net/http"

	"github.com/gin-gonic/gin"
)

// dashboardObtentor é a interface (lado consumidor) do use case usado pelo controller.
type dashboardObtentor interface {
	Obter() (entity.DashboardEntity, error)
}

type DashboardController struct {
	obter dashboardObtentor
}

func NewDashboardController(
	obter dashboardObtentor,
) *DashboardController {
	return &DashboardController{obter: obter}
}

// Obter atende GET /dashboard.
func (dc *DashboardController) Obter(c *gin.Context) {
	dashboard, err := dc.obter.Obter()
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToDashboardDTO(dashboard))
}
