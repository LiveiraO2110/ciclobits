package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Interface (lado consumidor) do use case usado pelo controller.
type necessidadesCalculador interface {
	Calcular(numeros []string) (entity.NecessidadesEntity, error)
}

type NecessidadeController struct {
	calcular necessidadesCalculador
}

func NewNecessidadeController(
	calcular necessidadesCalculador,
) *NecessidadeController {
	return &NecessidadeController{calcular: calcular}
}

// Calcular atende POST /necessidades/calcular. Corpo vazio equivale a {} (todos os pedidos abertos).
func (nc *NecessidadeController) Calcular(c *gin.Context) {
	var req dto.NecessidadesRequest
	if c.Request.ContentLength != 0 && !lerJSON(c, &req) {
		return
	}

	necessidades, err := nc.calcular.Calcular(req.Pedidos)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, mapper.ToNecessidadesDTO(necessidades))
}
