package mapper

import (
	"reflect"
	"testing"

	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
)

func TestPedidoDetalheDTO(t *testing.T) {
	situacao := "falta_material"
	e := entity.PedidoDetalheEntity{
		PedidoEntity: entity.PedidoEntity{
			Numero: "PV-001", Cliente: "Loja", Produto: entity.ProdutoEntity{Codigo: "P001", Descricao: "Urbana"},
			Quantidade: 5, DataPedido: data("2026-11-01"), DataEntrega: data("2026-11-20"), Prioridade: "alta", Status: "pendente",
		},
		QuantidadeProduzida: 1, QuantidadeAProduzir: 4, DiasParaEntrega: -2, Materiais: &situacao,
		Ordens: []entity.ResumoOrdemEntity{{Numero: "OP-0001", Status: "planejada", Atrasada: true}},
	}
	esperado := dto.PedidoDetalheDTO{
		PedidoDTO: dto.PedidoDTO{Numero: "PV-001", Cliente: "Loja", Produto: "P001", ProdutoDescricao: "Urbana", Quantidade: 5,
			DataPedido: "2026-11-01", DataEntrega: "2026-11-20", Prioridade: "alta", Status: "pendente"},
		QuantidadeProduzida: 1, QuantidadeAProduzir: 4, DiasParaEntrega: -2, Materiais: &situacao,
		Ordens: []dto.ResumoOrdemDTO{{Numero: "OP-0001", Status: "planejada", Atrasada: true}},
	}
	if d := ToPedidoDetalheDTO(e); !reflect.DeepEqual(d, esperado) {
		t.Fatalf("DTO = %+v", d)
	}

	// Sem ordens: lista vazia (nunca null no JSON).
	e.Ordens = nil
	if d := ToPedidoDetalheDTO(e); d.Ordens == nil || len(d.Ordens) != 0 {
		t.Fatalf("ordens = %#v", d.Ordens)
	}
}
