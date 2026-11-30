package controller

import (
	"ciclobits/internal/app/persistence/mapper"
	usecase "ciclobits/internal/app/use_case/dashboard"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DashboardController struct {
	obter *usecase.ObterDashboard
}

func NewDashboardController(
	obter *usecase.ObterDashboard,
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
