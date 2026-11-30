package regras

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

// OrdemAberta: ordem que ainda ocupa a programação (não concluída nem cancelada).
func OrdemAberta(status string) bool {
	return status == model.OrdemProducaoPlanejada ||
		status == model.OrdemProducaoLiberada ||
		status == model.OrdemProducaoEmProducao
}

func StatusOrdemValido(status string) bool {
	return OrdemAberta(status) ||
		status == model.OrdemProducaoConcluida ||
		status == model.OrdemProducaoCancelada
}

func PrioridadeValida(p string) bool {
	return p == model.PrioridadeAlta || p == model.PrioridadeNormal || p == model.PrioridadeBaixa
}

// TransicaoPermitida: planejada → liberada → em_producao → concluida e
// planejada | liberada | em_producao → cancelada.
func TransicaoPermitida(de, para string) bool {
	if para == model.OrdemProducaoCancelada {
		return OrdemAberta(de)
	}
	switch de {
	case model.OrdemProducaoPlanejada:
		return para == model.OrdemProducaoLiberada
	case model.OrdemProducaoLiberada:
		return para == model.OrdemProducaoEmProducao
	case model.OrdemProducaoEmProducao:
		return para == model.OrdemProducaoConcluida
	}
	return false
}

// QuantidadeRestante = planejada − produzida (mínimo 0).
func QuantidadeRestante(o entity.OrdemProducaoEntity) int {
	return max(int(o.QuantidadePlanejada)-int(o.QuantidadeProduzida), 0)
}

// CargaDias = unidades restantes ÷ capacidade diária, arredondado para cima.
func CargaDias(unidadesRestantes int, capacidadeUnDia int16) int {
	if capacidadeUnDia <= 0 || unidadesRestantes <= 0 {
		return 0
	}
	c := int(capacidadeUnDia)
	return (unidadesRestantes + c - 1) / c
}
