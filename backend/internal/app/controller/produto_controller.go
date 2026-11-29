package controller

import (
	usecase "ciclobits/internal/app/use_case/produto"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProdutoController struct {
	listar *usecase.ListarProdutos
}

func NewProdutoController(listar *usecase.ListarProdutos) *ProdutoController {
	return &ProdutoController{listar: listar}
}

func (pc *ProdutoController) Listar(c *gin.Context) {
	produtos, err := pc.listar.Listar()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"erro": "Erro ao listar produtos",
		})
		return
	}

	c.JSON(http.StatusOK, produtos)
}
