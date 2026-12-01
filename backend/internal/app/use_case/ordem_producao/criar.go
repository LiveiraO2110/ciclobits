package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// CriarOrdem cria uma ordem de produção (POST /ordens-producao).
type CriarOrdem struct {
	repo        ordemRepositorio
	pedidoRepo  pedidoRepositorio
	produtoRepo produtoBuscador
	linhaRepo   linhaBuscador
	cenario     carregadorCenario
}

func NewCriarOrdem(
	repo ordemRepositorio,
	pedidoRepo pedidoRepositorio,
	produtoRepo produtoBuscador,
	linhaRepo linhaBuscador,
	cenario carregadorCenario,
) *CriarOrdem {
	return &CriarOrdem{repo: repo, pedidoRepo: pedidoRepo, produtoRepo: produtoRepo, linhaRepo: linhaRepo, cenario: cenario}
}

// NovaOrdem são os dados de entrada (schema OrdemEntrada) já com as datas convertidas.
type NovaOrdem struct {
	Numero              *string // nil = gerar o próximo número livre
	Produto             string
	Pedido              *string // nil = ordem para estoque
	QuantidadePlanejada int
	Linha               string
	Prioridade          string
	DataInicioPrevista  time.Time
	DataFimPrevista     time.Time
	Observacao          *string
}

func (c *CriarOrdem) Criar(nova NovaOrdem) (entity.OrdemProducaoEntity, error) {
	// --- 400: domínio dos campos --- //
	if err := validarQuantidade("quantidade_planejada", nova.QuantidadePlanejada, 1); err != nil {
		return entity.OrdemProducaoEntity{}, err
	}
	if err := validarPrioridade(nova.Prioridade); err != nil {
		return entity.OrdemProducaoEntity{}, err
	}

	// --- 409: número duplicado --- //
	numero := ""
	if nova.Numero != nil && *nova.Numero != "" {
		numero = *nova.Numero
		existe, err := c.repo.ExisteNumero(numero)
		if err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
		if existe {
			return entity.OrdemProducaoEntity{}, erro.Conflito("NUMERO_DUPLICADO", "Já existe uma ordem com o número "+numero+".")
		}
	} else {
		var err error
		if numero, err = c.repo.ProximoNumero(); err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
	}

	// --- 422: regras de negócio --- //
	produto, err := c.produtoRepo.BuscarPorCodigo(nova.Produto)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("PRODUTO_INEXISTENTE", "Produto "+nova.Produto+" não existe.",
			erro.Detalhe{Campo: "produto", Mensagem: "não encontrado"})
	}
	if err != nil {
		return entity.OrdemProducaoEntity{}, err
	}
	if !produto.Ativo {
		return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("PRODUTO_INATIVO", "Produto "+produto.Codigo+" está inativo.",
			erro.Detalhe{Campo: "produto", Mensagem: "inativo"})
	}
	if nova.QuantidadePlanejada < int(produto.LoteMinimo) {
		return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("LOTE_MINIMO_NAO_ATINGIDO",
			fmt.Sprintf("A quantidade planejada (%d) é menor que o lote mínimo do produto (%d).", nova.QuantidadePlanejada, produto.LoteMinimo),
			erro.Detalhe{Campo: "quantidade_planejada", Mensagem: fmt.Sprintf("mínimo %d", produto.LoteMinimo)})
	}

	if _, err := c.linhaRepo.BuscarPorCodigo(nova.Linha); errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("LINHA_INEXISTENTE", "Linha de produção "+nova.Linha+" não existe.",
			erro.Detalhe{Campo: "linha", Mensagem: "não encontrada"})
	} else if err != nil {
		return entity.OrdemProducaoEntity{}, err
	}

	if nova.Pedido != nil {
		pedido, err := c.pedidoRepo.BuscarPorNumero(*nova.Pedido)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("PEDIDO_INEXISTENTE", "Pedido "+*nova.Pedido+" não existe.",
				erro.Detalhe{Campo: "pedido", Mensagem: "não encontrado"})
		}
		if err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
		if pedido.ProdutoCodigo != produto.Codigo {
			return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("PEDIDO_DE_OUTRO_PRODUTO",
				fmt.Sprintf("O pedido %s é do produto %s, não do %s.", pedido.Numero, pedido.ProdutoCodigo, produto.Codigo),
				erro.Detalhe{Campo: "pedido", Mensagem: "produto diferente"})
		}
		if pedido.Status == model.PedidoAtendido || pedido.Status == model.PedidoCancelado {
			return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("PEDIDO_ENCERRADO",
				"O pedido "+pedido.Numero+" está "+pedido.Status+".",
				erro.Detalhe{Campo: "pedido", Mensagem: pedido.Status})
		}
	}

	if nova.DataFimPrevista.Before(nova.DataInicioPrevista) {
		return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("DATAS_INVALIDAS",
			"A data de fim prevista deve ser maior ou igual à data de início prevista.",
			erro.Detalhe{Campo: "data_fim_prevista", Mensagem: "anterior a data_inicio_prevista"})
	}

	// --- Entra no fim da sequência da linha --- //
	abertas, err := c.repo.ListarAbertasDaLinha(nova.Linha)
	if err != nil {
		return entity.OrdemProducaoEntity{}, err
	}

	ordem := model.OrdemProducao{
		Numero:               numero,
		LinhaCodigo:          nova.Linha,
		ProdutoCodigo:        produto.Codigo,
		PedidoNumero:         nova.Pedido,
		Prioridade:           nova.Prioridade,
		SequenciaProgramacao: int16(len(abertas) + 1),
		QuantidadePlanejada:  int16(nova.QuantidadePlanejada),
		QuantidadeProduzida:  0,
		QuantidadeRefugada:   0,
		DataEmissao:          regras.DataReferencia(),
		DataInicioPrevista:   nova.DataInicioPrevista,
		DataFimPrevista:      nova.DataFimPrevista,
		Status:               model.OrdemProducaoPlanejada,
		Observacao:           nova.Observacao,
	}
	// Garante a sequência contígua mesmo que a linha estivesse com "buracos".
	alteradas := resequenciar(abertas, &ordem, len(abertas)+1)

	if err := c.repo.Criar(ordem); err != nil {
		return entity.OrdemProducaoEntity{}, err
	}
	if len(alteradas) > 0 {
		if err := c.repo.SalvarVarias(alteradas); err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
	}
	// Primeira ordem vinculada: o pedido sai de aceito e passa a pendente.
	if nova.Pedido != nil {
		if err := avancarPedido(c.pedidoRepo, *nova.Pedido, model.PedidoPendente); err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
	}

	return ordemCalculada(c.cenario, numero)
}
