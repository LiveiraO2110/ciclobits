package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Interface (lado consumidor) do use case usado pelo controller.
type dadosRestaurador interface {
	Restaurar() error
}

type AdministracaoController struct {
	restaurar_dados dadosRestaurador
}

func NewAdministracaoController(
	restaurar_dados dadosRestaurador,
) *AdministracaoController {
	return &AdministracaoController{restaurar_dados: restaurar_dados}
}

// Restaurar trata POST /admin/restaurar-dados: recarrega o seed e responde 204 sem corpo.
func (ctrl *AdministracaoController) Restaurar(c *gin.Context) {
	if err := ctrl.restaurar_dados.Restaurar(); err != nil {
		responderErro(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
