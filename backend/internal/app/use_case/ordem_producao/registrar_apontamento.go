package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
	"fmt"
	"math"
	"time"
)

// RegistrarApontamento registra um apontamento de produção em uma ordem (POST /ordens-producao/{numero}/apontamentos).
type RegistrarApontamento struct {
	repo       apontamentoRepositorio
	ordemRepo  ordemRepositorio
	pedidoRepo pedidoRepositorio
	cenario    carregadorCenario
}

func NewRegistrarApontamento(
	repo apontamentoRepositorio,
	ordemRepo ordemRepositorio,
	pedidoRepo pedidoRepositorio,
	cenario carregadorCenario,
) *RegistrarApontamento {
	return &RegistrarApontamento{repo: repo, ordemRepo: ordemRepo, pedidoRepo: pedidoRepo, cenario: cenario}
}

type NovoApontamento struct {
	Data                time.Time
	QuantidadeProduzida int
	QuantidadeRefugada  int
}

// Registrar soma as quantidades à ordem e retorna a ordem já atualizada.
func (r *RegistrarApontamento) Registrar(numero string, novo NovoApontamento) (entity.OrdemProducaoEntity, error) {
	ordem, err := buscarOrdem(r.ordemRepo, numero)
	if err != nil {
		return entity.OrdemProducaoEntity{}, err
	}

	if err := validarQuantidade("quantidade_produzida", novo.QuantidadeProduzida, 1); err != nil {
		return entity.OrdemProducaoEntity{}, err
	}
	if err := validarQuantidade("quantidade_refugada", novo.QuantidadeRefugada, 0); err != nil {
		return entity.OrdemProducaoEntity{}, err
	}

	if !regras.OrdemAberta(ordem.Status) {
		return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("ORDEM_ENCERRADA",
			"A ordem "+ordem.Numero+" está "+ordem.Status+" e não aceita apontamentos.")
	}

	restante := int(ordem.QuantidadePlanejada) - int(ordem.QuantidadeProduzida)
	if novo.QuantidadeProduzida > restante {
		return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("QUANTIDADE_EXCEDE_RESTANTE",
			fmt.Sprintf("A quantidade produzida (%d) excede o restante da ordem (%d).", novo.QuantidadeProduzida, restante),
			erro.Detalhe{Campo: "quantidade_produzida", Mensagem: fmt.Sprintf("máximo %d", restante)})
	}
	if int(ordem.QuantidadeRefugada)+novo.QuantidadeRefugada > math.MaxInt16 {
		return entity.OrdemProducaoEntity{}, erro.RequisicaoInvalida("QUANTIDADE_INVALIDA", "Total refugado excede o limite.",
			erro.Detalhe{Campo: "quantidade_refugada", Mensagem: "valor muito alto"})
	}

	// Refugo não conta como produzido.
	ordem.QuantidadeProduzida += int16(novo.QuantidadeProduzida)
	ordem.QuantidadeRefugada += int16(novo.QuantidadeRefugada)

	if ordem.QuantidadeProduzida >= ordem.QuantidadePlanejada {
		ordem.Status = model.OrdemProducaoConcluida
		data := novo.Data
		ordem.DataConclusao = &data
	} else {
		ordem.Status = model.OrdemProducaoEmProducao
	}

	apontamento := model.Apontamento{
		OrdemProducaoNumero: ordem.Numero,
		Data:                novo.Data,
		QuantidadeProduzida: int16(novo.QuantidadeProduzida),
		QuantidadeRefugada:  int16(novo.QuantidadeRefugada),
	}
	ordens := []model.OrdemProducao{ordem}
	if ordem.Status == model.OrdemProducaoConcluida {
		// Concluída, a ordem sai da fila: renumera as abertas da linha.
		abertas, err := r.ordemRepo.ListarAbertasDaLinha(ordem.LinhaCodigo)
		if err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
		ordens = append(ordens, resequenciar(abertas, &ordem, 0)...)
	}

	if err := r.repo.RegistrarComOrdens(apontamento, ordens...); err != nil {
		return entity.OrdemProducaoEntity{}, err
	}
	// Primeira produção de uma ordem vinculada: o pedido passa a em_producao.
	if ordem.PedidoNumero != nil {
		if err := avancarPedido(r.pedidoRepo, *ordem.PedidoNumero, model.PedidoEmProducao); err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
	}

	return ordemCalculada(r.cenario, numero)
}
