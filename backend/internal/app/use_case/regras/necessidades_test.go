package regras

import (
	"reflect"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/testutil"
)

func estruturasNecessidade() map[string][]entity.ComponenteEntity {
	m1 := entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro alumínio", UnidadeMedida: "UN"}
	m2 := entity.MaterialEntity{Codigo: "M002", Descricao: "Tinta", UnidadeMedida: "L"}
	return map[string][]entity.ComponenteEntity{
		"P001": {
			{Material: m1, Quantidade: 1},
			{Material: m2, Quantidade: 2, PerdaPercentual: testutil.Ptr(10.0)},
		},
	}
}

func TestReservarPedidosPorDataDeEntrega(t *testing.T) {
	saldos := map[string]float64{"M001": 8, "M002": 28}
	pedidos := []DemandaPedido{
		{Numero: "PV-001", Produto: "P001", Quantidade: 5, DataEntrega: testutil.Data("2026-11-20")},
		{Numero: "PV-002", Produto: "P001", Quantidade: 5, DataEntrega: testutil.Data("2026-11-15")},
	}

	faltas := ReservarPedidos(pedidos, estruturasNecessidade(), saldos)

	// PV-002 reserva primeiro (5 M001, 11 M002); PV-001 fica sem 2 M001.
	if f := faltas["PV-002"]; len(f) != 0 {
		t.Fatalf("PV-002 não deveria ter falta, veio %+v", f)
	}
	f := faltas["PV-001"]
	if len(f) != 1 || f[0].Material.Codigo != "M001" || f[0].Quantidade != 2 {
		t.Fatalf("PV-001: esperava falta de 2 M001, veio %+v", f)
	}
	// O mapa de saldos do chamador não é alterado.
	if !reflect.DeepEqual(saldos, map[string]float64{"M001": 8, "M002": 28}) {
		t.Fatalf("saldos do chamador foram alterados: %v", saldos)
	}
}

func TestReservarPedidosDesempatePorNumero(t *testing.T) {
	saldos := map[string]float64{"M001": 5, "M002": 100}
	entrega := testutil.Data("2026-11-20")
	pedidos := []DemandaPedido{
		{Numero: "PV-009", Produto: "P001", Quantidade: 5, DataEntrega: entrega},
		{Numero: "PV-003", Produto: "P001", Quantidade: 5, DataEntrega: entrega},
	}

	faltas := ReservarPedidos(pedidos, estruturasNecessidade(), saldos)

	if len(faltas["PV-003"]) != 0 {
		t.Fatalf("PV-003 (menor número) deveria reservar primeiro, veio %+v", faltas["PV-003"])
	}
	if f := faltas["PV-009"]; len(f) != 1 || f[0].Quantidade != 5 {
		t.Fatalf("PV-009: esperava falta de 5 M001, veio %+v", f)
	}
}

func TestReservarPedidosMaterialSemEstoqueEQuantidadeZero(t *testing.T) {
	pedidos := []DemandaPedido{
		{Numero: "PV-001", Produto: "P001", Quantidade: 2, DataEntrega: testutil.Data("2026-11-20")},
		{Numero: "PV-002", Produto: "P001", Quantidade: 0, DataEntrega: testutil.Data("2026-11-10")},
		{Numero: "PV-003", Produto: "SEM-ESTRUTURA", Quantidade: 3, DataEntrega: testutil.Data("2026-11-10")},
	}

	faltas := ReservarPedidos(pedidos, estruturasNecessidade(), map[string]float64{"M001": 10})

	esperado := []Falta{{Material: estruturasNecessidade()["P001"][1].Material, Quantidade: 4.4}}
	if !reflect.DeepEqual(faltas["PV-001"], esperado) {
		t.Fatalf("PV-001: esperava falta de 4.4 M002 (sem estoque), veio %+v", faltas["PV-001"])
	}
	if len(faltas["PV-002"]) != 0 || len(faltas["PV-003"]) != 0 {
		t.Fatalf("quantidade zero ou produto sem estrutura não geram falta, veio %+v", faltas)
	}
}
