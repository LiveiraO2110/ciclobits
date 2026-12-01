package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Interfaces (lado consumidor) dos use cases usados pelo controller.
type estoqueListador interface {
	Listar() ([]entity.EstoqueEntity, error)
}

type entradaEstoqueRegistrador interface {
	Registrar(material string, quantidade float64) (entity.EstoqueEntity, error)
}

type EstoqueController struct {
	listar            estoqueListador
	registrar_entrada entradaEstoqueRegistrador
}

func NewEstoqueController(
	listar estoqueListador,
	registrar_entrada entradaEstoqueRegistrador,
) *EstoqueController {
	return &EstoqueController{listar: listar, registrar_entrada: registrar_entrada}
}

// Listar atende GET /estoque.
func (ec *EstoqueController) Listar(c *gin.Context) {
	itens, err := ec.listar.Listar()
	if err != nil {
		responderErro(c, err)
		return
	}

	resposta := make([]dto.EstoqueDTO, 0, len(itens))
	for _, e := range itens {
		resposta = append(resposta, mapper.ToEstoqueDTO(e))
	}
	c.JSON(http.StatusOK, resposta)
}

// RegistrarEntrada atende POST /estoque/{material}/entrada.
func (ec *EstoqueController) RegistrarEntrada(c *gin.Context) {
	var req dto.EntradaEstoqueRequest
	if !lerJSON(c, &req) {
		return
	}
	v := campos{}
	v.obrigatorio("quantidade", req.Quantidade != nil)
	if err := v.erro(); err != nil {
		responderErro(c, err)
		return
	}

	estoque, err := ec.registrar_entrada.Registrar(c.Param("material"), *req.Quantidade)
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToEstoqueDTO(estoque))
}
