package regras

import (
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

var todosStatus = []string{
	model.OrdemProducaoPlanejada,
	model.OrdemProducaoLiberada,
	model.OrdemProducaoEmProducao,
	model.OrdemProducaoConcluida,
	model.OrdemProducaoCancelada,
}

func TestOrdemAbertaEStatusValido(t *testing.T) {
	casos := []struct {
		status         string
		aberta, valido bool
	}{
		{model.OrdemProducaoPlanejada, true, true},
		{model.OrdemProducaoLiberada, true, true},
		{model.OrdemProducaoEmProducao, true, true},
		{model.OrdemProducaoConcluida, false, true},
		{model.OrdemProducaoCancelada, false, true},
		{"", false, false},
		{"atrasada", false, false},
		{"PLANEJADA", false, false},
	}
	for _, c := range casos {
		t.Run(c.status, func(t *testing.T) {
			if got := OrdemAberta(c.status); got != c.aberta {
				t.Errorf("OrdemAberta(%q) = %v, esperado %v", c.status, got, c.aberta)
			}
			if got := StatusOrdemValido(c.status); got != c.valido {
				t.Errorf("StatusOrdemValido(%q) = %v, esperado %v", c.status, got, c.valido)
			}
		})
	}
}

func TestPrioridadeValida(t *testing.T) {
	for _, p := range []string{"alta", "normal", "baixa"} {
		if !PrioridadeValida(p) {
			t.Errorf("prioridade %q deveria ser válida", p)
		}
	}
	for _, p := range []string{"", "urgente", "Alta"} {
		if PrioridadeValida(p) {
			t.Errorf("prioridade %q deveria ser inválida", p)
		}
	}
}

func TestTransicaoPermitida(t *testing.T) {
	// Matriz completa: só as transições abaixo são permitidas.
	permitidas := map[[2]string]bool{
		{model.OrdemProducaoPlanejada, model.OrdemProducaoLiberada}:   true,
		{model.OrdemProducaoLiberada, model.OrdemProducaoEmProducao}:  true,
		{model.OrdemProducaoEmProducao, model.OrdemProducaoConcluida}: true,
		{model.OrdemProducaoPlanejada, model.OrdemProducaoCancelada}:  true,
		{model.OrdemProducaoLiberada, model.OrdemProducaoCancelada}:   true,
		{model.OrdemProducaoEmProducao, model.OrdemProducaoCancelada}: true,
	}
	for _, de := range todosStatus {
		for _, para := range todosStatus {
			esperado := permitidas[[2]string{de, para}]
			if got := TransicaoPermitida(de, para); got != esperado {
				t.Errorf("TransicaoPermitida(%s → %s) = %v, esperado %v", de, para, got, esperado)
			}
		}
	}
	if TransicaoPermitida("desconhecido", model.OrdemProducaoLiberada) {
		t.Error("status de origem desconhecido não deveria permitir transição")
	}
}

func TestQuantidadeRestante(t *testing.T) {
	casos := []struct {
		planejada, produzida int16
		esperado             int
	}{
		{10, 3, 7},
		{10, 10, 0},
		{5, 8, 0}, // produção acima do planejado não fica negativa
		{0, 0, 0},
	}
	for _, c := range casos {
		o := entity.OrdemProducaoEntity{QuantidadePlanejada: c.planejada, QuantidadeProduzida: c.produzida}
		if got := QuantidadeRestante(o); got != c.esperado {
			t.Errorf("QuantidadeRestante(%d/%d) = %d, esperado %d", c.produzida, c.planejada, got, c.esperado)
		}
	}
}

func TestCargaDias(t *testing.T) {
	casos := []struct {
		nome       string
		unidades   int
		capacidade int16
		esperado   int
	}{
		{"sem unidades", 0, 10, 0},
		{"unidades negativas", -5, 10, 0},
		{"capacidade zero", 10, 0, 0},
		{"capacidade negativa", 10, -1, 0},
		{"exatamente um dia", 10, 10, 1},
		{"arredonda para cima", 11, 10, 2},
		{"menos de um dia conta como um", 1, 10, 1},
		{"vários dias", 25, 10, 3},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := CargaDias(c.unidades, c.capacidade); got != c.esperado {
				t.Fatalf("CargaDias(%d, %d) = %d, esperado %d", c.unidades, c.capacidade, got, c.esperado)
			}
		})
	}
}
