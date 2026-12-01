package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Interfaces (lado consumidor) dos use cases usados pelo controller.
type produtosListador interface {
	Listar() ([]entity.ProdutoEntity, error)
}

type produtoBuscador interface {
	Buscar(codigo string) (entity.ProdutoEntity, error)
}

type estruturaObtentor interface {
	ObterEstrturaProduto(codigo string) (entity.EstruturaProdutoEntity, error)
}

type producaoSimulador interface {
	Simular(codigoProduto string, quantidade int) (entity.SimulacaoEntity, error)
}

type ProdutoController struct {
	listar           produtosListador
	buscar_codigo    produtoBuscador
	buscar_estrutura estruturaObtentor
	simular          producaoSimulador
}

func NewProdutoController(
	listar produtosListador,
	buscar_codigo produtoBuscador,
	simular producaoSimulador,
	buscar_estrutura estruturaObtentor,
) *ProdutoController {
	return &ProdutoController{
		listar:           listar,
		buscar_codigo:    buscar_codigo,
		simular:          simular,
		buscar_estrutura: buscar_estrutura,
	}
}

func (pc *ProdutoController) Listar(c *gin.Context) {
	produtos, err := pc.listar.Listar()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"erro": err.Error(),
		})
		return
	}

	produtosDTO := make([]dto.ProdutoDTO, 0)

	for _, entity := range produtos {
		produtosDTO = append(produtosDTO, mapper.ToProdutoDTO(entity))
	}

	c.JSON(http.StatusOK, produtosDTO)
}

func (pc *ProdutoController) BuscarId(c *gin.Context) {
	produto, err := pc.buscar_codigo.Buscar(c.Param("codigo"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"erro": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, mapper.ToProdutoDTO(produto))
}

func (pc *ProdutoController) BuscarEstrutura(c *gin.Context) {
	estrutura, err := pc.buscar_estrutura.ObterEstrturaProduto(c.Param("codigo"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, mapper.ToEstruturaProdutoDTO(estrutura))
}

// Simular atende POST /produtos/{codigo}/simulacao.
func (pc *ProdutoController) Simular(c *gin.Context) {
	var req dto.SimulacaoRequest
	if !lerJSON(c, &req) {
		return
	}
	v := campos{}
	v.obrigatorio("quantidade", req.Quantidade != nil)
	if err := v.erro(); err != nil {
		responderErro(c, err)
		return
	}

	simulacao, err := pc.simular.Simular(c.Param("codigo"), *req.Quantidade)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, mapper.ToSimulacaoDTO(simulacao))
}
