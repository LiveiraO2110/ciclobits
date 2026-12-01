package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Interfaces (lado consumidor) dos use cases usados pelo controller.
type linhasListador interface {
	Listar() ([]entity.LinhaDetalheEntity, error)
}

type linhaObtentor interface {
	Obter(codigo string) (entity.LinhaDetalheEntity, error)
}

type LinhaProducaoController struct {
	listar linhasListador
	obter  linhaObtentor
}

func NewLinhaProducaoController(
	listar linhasListador,
	obter linhaObtentor,
) *LinhaProducaoController {
	return &LinhaProducaoController{listar: listar, obter: obter}
}

// Listar atende GET /linhas-producao.
func (lc *LinhaProducaoController) Listar(c *gin.Context) {
	linhas, err := lc.listar.Listar()
	if err != nil {
		responderErro(c, err)
		return
	}

	resposta := make([]dto.LinhaDetalheDTO, 0, len(linhas))
	for _, l := range linhas {
		resposta = append(resposta, mapper.ToLinhaDetalheDTO(l))
	}
	c.JSON(http.StatusOK, resposta)
}

// Obter atende GET /linhas-producao/{codigo}.
func (lc *LinhaProducaoController) Obter(c *gin.Context) {
	linha, err := lc.obter.Obter(c.Param("codigo"))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToLinhaDetalheDTO(linha))
}
