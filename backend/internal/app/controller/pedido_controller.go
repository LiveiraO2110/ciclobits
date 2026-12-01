package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/mapper"
	usecase "ciclobits/internal/app/use_case/pedido"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Interfaces (lado consumidor) dos use cases usados pelo controller.
type pedidosListador interface {
	Listar(status []string, atendivel *bool) ([]entity.PedidoDetalheEntity, error)
}

type pedidoCriador interface {
	Criar(novo usecase.NovoPedido) (entity.PedidoDetalheEntity, error)
}

type pedidoObtentor interface {
	Obter(numero string) (entity.PedidoDetalheEntity, error)
}

type PedidoController struct {
	listar pedidosListador
	criar  pedidoCriador
	obter  pedidoObtentor
}

func NewPedidoController(
	listar pedidosListador,
	criar pedidoCriador,
	obter pedidoObtentor,
) *PedidoController {
	return &PedidoController{listar: listar, criar: criar, obter: obter}
}

// Listar atende GET /pedidos?status=a,b&atendivel=true.
func (pc *PedidoController) Listar(c *gin.Context) {
	// status aceita "a,b" (style form, explode false) e também status=a&status=b.
	var status []string
	for _, valor := range c.QueryArray("status") {
		for _, s := range strings.Split(valor, ",") {
			if s = strings.TrimSpace(s); s != "" {
				status = append(status, s)
			}
		}
	}

	var atendivel *bool
	if valor, ok := c.GetQuery("atendivel"); ok {
		v, err := strconv.ParseBool(valor)
		if err != nil {
			responderErro(c, erro.RequisicaoInvalida("ATENDIVEL_INVALIDO", "Parâmetro atendivel inválido: use true ou false.",
				erro.Detalhe{Campo: "atendivel", Mensagem: "valor '" + valor + "' não é booleano"}))
			return
		}
		atendivel = &v
	}

	pedidos, err := pc.listar.Listar(status, atendivel)
	if err != nil {
		responderErro(c, err)
		return
	}

	resposta := make([]dto.PedidoDetalheDTO, 0, len(pedidos))
	for _, p := range pedidos {
		resposta = append(resposta, mapper.ToPedidoDetalheDTO(p))
	}
	c.JSON(http.StatusOK, resposta)
}

// Criar atende POST /pedidos. O corpo é lido campo a campo para apontar
// nos detalhes do erro quais campos vieram ausentes ou com tipo inválido.
func (pc *PedidoController) Criar(c *gin.Context) {
	var corpo map[string]json.RawMessage
	if !lerJSON(c, &corpo) {
		return
	}

	v := campos{}
	tipoInvalido := map[string]bool{}
	texto := func(campo string) *string { return campoJSON[string](corpo, campo, &v, tipoInvalido) }

	numero := texto("numero")
	cliente := texto("cliente")
	produto := texto("produto")
	quantidade := campoJSON[int](corpo, "quantidade", &v, tipoInvalido)
	dataPedido := texto("data_pedido")
	dataEntrega := texto("data_entrega")
	prioridade := texto("prioridade")
	status := texto("status")

	// Ausente ou null = obrigatório (exceto se já acusado como tipo inválido).
	obrigatorio := func(campo string, presente bool) {
		if !tipoInvalido[campo] {
			v.obrigatorio(campo, presente)
		}
	}
	obrigatorio("cliente", cliente != nil)
	obrigatorio("produto", produto != nil)
	obrigatorio("quantidade", quantidade != nil)
	obrigatorio("data_pedido", dataPedido != nil)
	obrigatorio("data_entrega", dataEntrega != nil)
	obrigatorio("prioridade", prioridade != nil)
	inicio := v.data("data_pedido", dataPedido, false)
	fim := v.data("data_entrega", dataEntrega, false)
	if err := v.erro(); err != nil {
		responderErro(c, err)
		return
	}

	pedido, err := pc.criar.Criar(usecase.NovoPedido{
		Numero:      numero,
		Cliente:     *cliente,
		Produto:     *produto,
		Quantidade:  *quantidade,
		DataPedido:  *inicio,
		DataEntrega: *fim,
		Prioridade:  *prioridade,
		Status:      status,
	})
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.ToPedidoDetalheDTO(pedido))
}

// campoJSON decodifica um campo do corpo: nil se ausente, null ou de tipo inválido
// (neste caso registra o detalhe "tipo inválido" e marca o campo em invalidos).
func campoJSON[T any](corpo map[string]json.RawMessage, campo string, v *campos, invalidos map[string]bool) *T {
	bruto, ok := corpo[campo]
	if !ok {
		return nil
	}
	var valor *T
	if err := json.Unmarshal(bruto, &valor); err != nil {
		invalidos[campo] = true
		v.detalhes = append(v.detalhes, erro.Detalhe{Campo: campo, Mensagem: "tipo inválido"})
		return nil
	}
	return valor
}

// Obter atende GET /pedidos/{numero}.
func (pc *PedidoController) Obter(c *gin.Context) {
	pedido, err := pc.obter.Obter(c.Param("numero"))
	if err != nil {
		responderErro(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.ToPedidoDetalheDTO(pedido))
}
