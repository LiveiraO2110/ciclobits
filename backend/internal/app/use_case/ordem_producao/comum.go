package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
	"errors"
	"fmt"
	"math"
	"sort"

	"gorm.io/gorm"
)

func buscarOrdem(repo ordemRepositorio, numero string) (model.OrdemProducao, error) {
	ordem, err := repo.BuscarPorNumero(numero)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.OrdemProducao{}, erro.NaoEncontrado("ORDEM_NAO_ENCONTRADA", "Ordem de produção "+numero+" não encontrada.")
	}
	return ordem, err
}

// ordemCalculada recarrega o cenário e devolve a ordem com atrasada, dias_de_folga e aviso_material.
func ordemCalculada(cenario carregadorCenario, numero string) (entity.OrdemProducaoEntity, error) {
	cen, err := cenario.Carregar()
	if err != nil {
		return entity.OrdemProducaoEntity{}, err
	}
	ordem, ok := cen.Ordem(numero)
	if !ok {
		return entity.OrdemProducaoEntity{}, erro.NaoEncontrado("ORDEM_NAO_ENCONTRADA", "Ordem de produção "+numero+" não encontrada.")
	}
	return ordem, nil
}

// validarQuantidade garante que o valor cabe na coluna (int16) e respeita o mínimo.
func validarQuantidade(campo string, valor, minimo int) error {
	if valor < minimo || valor > math.MaxInt16 {
		return erro.RequisicaoInvalida("QUANTIDADE_INVALIDA",
			fmt.Sprintf("O campo %s deve estar entre %d e %d.", campo, minimo, math.MaxInt16),
			erro.Detalhe{Campo: campo, Mensagem: fmt.Sprintf("valor %d fora do intervalo", valor)})
	}
	return nil
}

func validarPrioridade(prioridade string) error {
	if !regras.PrioridadeValida(prioridade) {
		return erro.RequisicaoInvalida("PRIORIDADE_INVALIDA",
			"Prioridade inválida: use alta, normal ou baixa.",
			erro.Detalhe{Campo: "prioridade", Mensagem: "valor '" + prioridade + "' fora do domínio"})
	}
	return nil
}

// resequenciar insere `ordem` na posição informada (1 = primeira) entre as ordens abertas
// da linha e renumera todas para manter as posições únicas e contíguas (1..n).
// posicao <= 0 mantém a ordem onde está (pela sequência atual).
// Se a ordem não estiver aberta, ela só sai da fila e as demais são renumeradas.
// Retorna as ordens cuja sequência mudou (inclusive `ordem`).
func resequenciar(abertasDaLinha []model.OrdemProducao, ordem *model.OrdemProducao, posicao int) []model.OrdemProducao {
	fila := make([]model.OrdemProducao, 0, len(abertasDaLinha)+1)
	for _, o := range abertasDaLinha {
		if o.Numero != ordem.Numero {
			fila = append(fila, o)
		}
	}
	sort.SliceStable(fila, func(i, j int) bool {
		return fila[i].SequenciaProgramacao < fila[j].SequenciaProgramacao
	})

	if regras.OrdemAberta(ordem.Status) {
		if posicao <= 0 {
			posicao = 1
			for _, o := range fila {
				if o.SequenciaProgramacao < ordem.SequenciaProgramacao {
					posicao++
				}
			}
		}
		posicao = min(posicao, len(fila)+1)
		fila = append(fila[:posicao-1], append([]model.OrdemProducao{*ordem}, fila[posicao-1:]...)...)
	}

	var alteradas []model.OrdemProducao
	for i := range fila {
		nova := int16(i + 1)
		if fila[i].Numero == ordem.Numero {
			ordem.SequenciaProgramacao = nova
			continue
		}
		if fila[i].SequenciaProgramacao != nova {
			fila[i].SequenciaProgramacao = nova
			alteradas = append(alteradas, fila[i])
		}
	}
	return alteradas
}

// ordemStatusPedido: ordem do ciclo do pedido (aceito → pendente → em_producao).
var ordemStatusPedido = map[string]int{
	model.PedidoAceito:     0,
	model.PedidoPendente:   1,
	model.PedidoEmProducao: 2,
}

// avancarPedido leva o pedido ao status informado só se isso for um avanço no ciclo
// aceito → pendente → em_producao (nunca regride nem mexe em atendido/cancelado).
func avancarPedido(repo pedidoRepositorio, numero, status string) error {
	pedido, err := repo.BuscarPorNumero(numero)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	atual, aberto := ordemStatusPedido[pedido.Status]
	if !aberto || atual >= ordemStatusPedido[status] {
		return nil
	}
	return repo.AtualizarStatus(numero, status)
}
