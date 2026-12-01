package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"
)

// CriarPedido cria um novo pedido (POST /pedidos).
type CriarPedido struct {
	repo        pedidoRepositorio
	produtoRepo produtoBuscador
	cenario     carregadorCenario
}

func NewCriarPedido(
	repo pedidoRepositorio,
	produtoRepo produtoBuscador,
	cenario carregadorCenario,
) *CriarPedido {
	return &CriarPedido{repo: repo, produtoRepo: produtoRepo, cenario: cenario}
}

// NovoPedido são os dados de entrada (schema PedidoEntrada) já com as datas convertidas.
type NovoPedido struct {
	Numero      *string // nil ou vazio = gerar o próximo número livre
	Cliente     string
	Produto     string
	Quantidade  int
	DataPedido  time.Time
	DataEntrega time.Time
	Prioridade  string
	Status      *string // nil = pendente
}

func (c *CriarPedido) Criar(novo NovoPedido) (entity.PedidoDetalheEntity, error) {
	// --- 400: domínio dos campos --- //
	cliente := strings.TrimSpace(novo.Cliente)
	if cliente == "" {
		return entity.PedidoDetalheEntity{}, erro.RequisicaoInvalida("CAMPOS_INVALIDOS", "Há campos ausentes ou inválidos na requisição.",
			erro.Detalhe{Campo: "cliente", Mensagem: "não pode ser vazio"})
	}
	if novo.Quantidade < 1 || novo.Quantidade > math.MaxInt16 {
		return entity.PedidoDetalheEntity{}, erro.RequisicaoInvalida("QUANTIDADE_INVALIDA",
			fmt.Sprintf("O campo quantidade deve estar entre 1 e %d.", math.MaxInt16),
			erro.Detalhe{Campo: "quantidade", Mensagem: fmt.Sprintf("valor %d fora do intervalo", novo.Quantidade)})
	}
	if !regras.PrioridadeValida(novo.Prioridade) {
		return entity.PedidoDetalheEntity{}, erro.RequisicaoInvalida("PRIORIDADE_INVALIDA",
			"Prioridade inválida: use alta, normal ou baixa.",
			erro.Detalhe{Campo: "prioridade", Mensagem: "valor '" + novo.Prioridade + "' fora do domínio"})
	}
	status := model.PedidoPendente
	if novo.Status != nil {
		status = *novo.Status
		if !statusPedidoValido(status) {
			return entity.PedidoDetalheEntity{}, erroStatusInvalido(status)
		}
	}

	// --- 409: número duplicado --- //
	numero := ""
	if novo.Numero != nil && *novo.Numero != "" {
		numero = *novo.Numero
		existe, err := c.repo.ExisteNumero(numero)
		if err != nil {
			return entity.PedidoDetalheEntity{}, err
		}
		if existe {
			return entity.PedidoDetalheEntity{}, erro.Conflito("NUMERO_DUPLICADO", "Já existe um pedido com o número "+numero+".")
		}
	} else {
		var err error
		if numero, err = c.repo.ProximoNumero(); err != nil {
			return entity.PedidoDetalheEntity{}, err
		}
	}

	// --- 422: regras de negócio --- //
	if status != model.PedidoPendente {
		return entity.PedidoDetalheEntity{}, erro.RegraDeNegocio("PEDIDO_STATUS_INICIAL_INVALIDO",
			"Um pedido novo só pode ser criado com status pendente.",
			erro.Detalhe{Campo: "status", Mensagem: "valor '" + status + "' não permitido na criação"})
	}

	produto, err := c.produtoRepo.BuscarPorCodigo(novo.Produto)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.PedidoDetalheEntity{}, erro.RegraDeNegocio("PRODUTO_INEXISTENTE", "Produto "+novo.Produto+" não existe.",
			erro.Detalhe{Campo: "produto", Mensagem: "não encontrado"})
	}
	if err != nil {
		return entity.PedidoDetalheEntity{}, err
	}
	if !produto.Ativo {
		return entity.PedidoDetalheEntity{}, erro.RegraDeNegocio("PRODUTO_INATIVO", "Produto "+produto.Codigo+" está inativo.",
			erro.Detalhe{Campo: "produto", Mensagem: "inativo"})
	}

	if novo.DataEntrega.Before(novo.DataPedido) {
		return entity.PedidoDetalheEntity{}, erro.RegraDeNegocio("DATAS_INVALIDAS",
			"A data de entrega deve ser maior ou igual à data do pedido.",
			erro.Detalhe{Campo: "data_entrega", Mensagem: "anterior a data_pedido"})
	}

	pedido := model.Pedido{
		Numero:        numero,
		Cliente:       cliente,
		ProdutoCodigo: produto.Codigo,
		Quantidade:    int16(novo.Quantidade),
		DataPedido:    novo.DataPedido,
		DataEntrega:   novo.DataEntrega,
		Prioridade:    novo.Prioridade,
		Status:        status,
	}
	if err := c.repo.Criar(pedido); err != nil {
		return entity.PedidoDetalheEntity{}, err
	}

	cen, err := c.cenario.Carregar()
	if err != nil {
		return entity.PedidoDetalheEntity{}, err
	}
	return pedidoDoCenario(cen, numero)
}
