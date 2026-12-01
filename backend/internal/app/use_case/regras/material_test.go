package regras

import (
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/testutil"
)

func TestNecessidade(t *testing.T) {
	casos := []struct {
		nome       string
		quantidade float64
		componente entity.ComponenteEntity
		esperado   float64
	}{
		{"sem perda", 3, entity.ComponenteEntity{Quantidade: 1.5}, 4.5},
		{"perda de 5%", 10, entity.ComponenteEntity{Quantidade: 2, PerdaPercentual: testutil.Ptr(5.0)}, 21},
		{"perda zero explícita", 7, entity.ComponenteEntity{Quantidade: 2, PerdaPercentual: testutil.Ptr(0.0)}, 14},
		{"perda de 100% dobra", 4, entity.ComponenteEntity{Quantidade: 1, PerdaPercentual: testutil.Ptr(100.0)}, 8},
		{"arredonda ruído de ponto flutuante", 3, entity.ComponenteEntity{Quantidade: 0.1}, 0.3},
		{"quantidade zero", 0, entity.ComponenteEntity{Quantidade: 2, PerdaPercentual: testutil.Ptr(10.0)}, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := Necessidade(c.quantidade, c.componente); got != c.esperado {
				t.Fatalf("Necessidade = %v, esperado %v", got, c.esperado)
			}
		})
	}
}

func TestSaldoLivre(t *testing.T) {
	casos := []struct {
		nome                  string
		disponivel, reservada float64
		esperado              float64
	}{
		{"sem reserva", 10, 0, 10},
		{"com reserva", 10, 3.3, 6.7},
		{"reserva maior que o disponível", 2, 5, -3},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := entity.EstoqueEntity{QuantidadeDisponivel: c.disponivel, QuantidadeReservada: c.reservada}
			if got := SaldoLivre(e); got != c.esperado {
				t.Fatalf("SaldoLivre = %v, esperado %v", got, c.esperado)
			}
		})
	}
}

func TestSituacaoMaterial(t *testing.T) {
	casos := []struct {
		nome                           string
		necessario, saldoLivre, minimo float64
		esperado                       string
	}{
		{"saldo menor que a necessidade", 10, 5, 0, entity.SituacaoFalta},
		{"sobra abaixo do mínimo", 10, 12, 5, entity.SituacaoAbaixoDoMinimo},
		{"sobra igual ao mínimo é suficiente", 10, 15, 5, entity.SituacaoSuficiente},
		{"saldo exato sem mínimo", 10, 10, 0, entity.SituacaoSuficiente},
		{"saldo exato com mínimo", 10, 10, 1, entity.SituacaoAbaixoDoMinimo},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := SituacaoMaterial(c.necessario, c.saldoLivre, c.minimo); got != c.esperado {
				t.Fatalf("SituacaoMaterial = %q, esperado %q", got, c.esperado)
			}
		})
	}
}

func TestArredondar(t *testing.T) {
	casos := map[float64]float64{
		25.500000000000004:  25.5,
		0.30000000000000004: 0.3,
		1.23449:             1.234,
		-2.0004:             -2,
		7:                   7,
	}
	for entrada, esperado := range casos {
		if got := Arredondar(entrada); got != esperado {
			t.Errorf("Arredondar(%v) = %v, esperado %v", entrada, got, esperado)
		}
	}
}

func TestFormatarQuantidade(t *testing.T) {
	casos := []struct {
		qtd      float64
		unidade  string
		esperado string
	}{
		{6, "UN", "6 un"},
		{2.5, "L", "2.5 l"},
		{0.125, "kg", "0.125 kg"},
	}
	for _, c := range casos {
		if got := FormatarQuantidade(c.qtd, c.unidade); got != c.esperado {
			t.Errorf("FormatarQuantidade(%v, %q) = %q, esperado %q", c.qtd, c.unidade, got, c.esperado)
		}
	}
}
