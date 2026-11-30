package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
	"errors"
	"time"

	"gorm.io/gorm"
)

// EditarOrdem edita a programação de uma ordem de produção (PATCH /ordens-producao/{numero}).
type EditarOrdem struct {
	repo      *repository.OrdemProducaoRepository
	linhaRepo *repository.LinhaProducaoRepository
	cenario   *regras.CarregadorCenario
}

func NewEditarOrdem(
	repo *repository.OrdemProducaoRepository,
	linhaRepo *repository.LinhaProducaoRepository,
	cenario *regras.CarregadorCenario,
) *EditarOrdem {
	return &EditarOrdem{repo: repo, linhaRepo: linhaRepo, cenario: cenario}
}

// AlteracaoOrdem: apenas os campos não nulos são alterados (schema OrdemAtualizacao).
type AlteracaoOrdem struct {
	Prioridade           *string
	Linha                *string
	SequenciaProgramacao *int
	DataInicioPrevista   *time.Time
	DataFimPrevista      *time.Time
	ObservacaoInformada  bool    // distingue "observacao": null (limpar) de campo ausente
	Observacao           *string // usado só se ObservacaoInformada
	Status               *string
}

func (e *EditarOrdem) Editar(numero string, alt AlteracaoOrdem) (entity.OrdemProducaoEntity, error) {
	ordem, err := buscarOrdem(e.repo, numero)
	if err != nil {
		return entity.OrdemProducaoEntity{}, err
	}

	// --- 400: domínio dos campos --- //
	if alt.Prioridade != nil {
		if err := validarPrioridade(*alt.Prioridade); err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
	}
	if alt.SequenciaProgramacao != nil {
		if err := validarQuantidade("sequencia_programacao", *alt.SequenciaProgramacao, 1); err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
	}
	if alt.Status != nil && !regras.StatusOrdemValido(*alt.Status) {
		return entity.OrdemProducaoEntity{}, erro.RequisicaoInvalida("STATUS_INVALIDO", "Status de ordem inválido: "+*alt.Status+".",
			erro.Detalhe{Campo: "status", Mensagem: "fora do domínio"})
	}

	// --- 422: ordem encerrada não muda mais --- //
	if !regras.OrdemAberta(ordem.Status) {
		return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("ORDEM_ENCERRADA",
			"A ordem "+ordem.Numero+" está "+ordem.Status+" e não pode ser alterada.")
	}

	if alt.Prioridade != nil {
		ordem.Prioridade = *alt.Prioridade
	}
	if alt.DataInicioPrevista != nil {
		ordem.DataInicioPrevista = *alt.DataInicioPrevista
	}
	if alt.DataFimPrevista != nil {
		ordem.DataFimPrevista = *alt.DataFimPrevista
	}
	if ordem.DataFimPrevista.Before(ordem.DataInicioPrevista) {
		return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("DATAS_INVALIDAS",
			"A data de fim prevista deve ser maior ou igual à data de início prevista.",
			erro.Detalhe{Campo: "data_fim_prevista", Mensagem: "anterior a data_inicio_prevista"})
	}
	if alt.ObservacaoInformada {
		ordem.Observacao = alt.Observacao
	}

	if alt.Status != nil && *alt.Status != ordem.Status {
		if !regras.TransicaoPermitida(ordem.Status, *alt.Status) {
			return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("TRANSICAO_DE_STATUS_INVALIDA",
				"Não é permitido mudar o status de "+ordem.Status+" para "+*alt.Status+".",
				erro.Detalhe{Campo: "status", Mensagem: "transição não permitida"})
		}
		ordem.Status = *alt.Status
		if ordem.Status == model.OrdemProducaoConcluida {
			hoje := regras.DataReferencia()
			ordem.DataConclusao = &hoje
		}
	}

	linhaAntiga := ordem.LinhaCodigo
	if alt.Linha != nil && *alt.Linha != linhaAntiga {
		if _, err := e.linhaRepo.BuscarPorCodigo(*alt.Linha); errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.OrdemProducaoEntity{}, erro.RegraDeNegocio("LINHA_INEXISTENTE", "Linha de produção "+*alt.Linha+" não existe.",
				erro.Detalhe{Campo: "linha", Mensagem: "não encontrada"})
		} else if err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
		ordem.LinhaCodigo = *alt.Linha
	}

	// --- Sequência: reordena as abertas da linha (e da linha antiga, se mudou) --- //
	posicao := 0 // mantém a posição atual
	if alt.SequenciaProgramacao != nil {
		posicao = *alt.SequenciaProgramacao
	} else if ordem.LinhaCodigo != linhaAntiga {
		posicao = 1 << 30 // vai para o fim da nova linha
	}

	abertasNova, err := e.repo.ListarAbertasDaLinha(ordem.LinhaCodigo)
	if err != nil {
		return entity.OrdemProducaoEntity{}, err
	}
	alteradas := resequenciar(abertasNova, &ordem, posicao)

	if ordem.LinhaCodigo != linhaAntiga {
		abertasAntiga, err := e.repo.ListarAbertasDaLinha(linhaAntiga)
		if err != nil {
			return entity.OrdemProducaoEntity{}, err
		}
		fora := model.OrdemProducao{Numero: ordem.Numero, Status: model.OrdemProducaoCancelada} // só para tirá-la da fila
		alteradas = append(alteradas, resequenciar(abertasAntiga, &fora, 0)...)
	}

	if err := e.repo.SalvarVarias(append(alteradas, ordem)); err != nil {
		return entity.OrdemProducaoEntity{}, err
	}

	return ordemCalculada(e.cenario, numero)
}
