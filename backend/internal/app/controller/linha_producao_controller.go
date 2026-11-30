package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/persistence/mapper"
	usecase "ciclobits/internal/app/use_case/linha_producao"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LinhaProducaoController struct {
	listar *usecase.ListarLinhas
	obter  *usecase.ObterLinha
}

func NewLinhaProducaoController(
	listar *usecase.ListarLinhas,
	obter *usecase.ObterLinha,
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
