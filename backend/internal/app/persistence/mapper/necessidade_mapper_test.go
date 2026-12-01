package mapper

import (
	"reflect"
	"testing"

	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
)

func TestToNecessidadesDTO(t *testing.T) {
	quadro := entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro", UnidadeMedida: "UN"}
	n := entity.NecessidadesEntity{
		Resumo: entity.ResumoNecessidadesEntity{ItensCalculados: 1, ItensEmFalta: 1, PedidosAtendiveis: 1, PedidosTotal: 2},
		Pedidos: []entity.PedidoNecessidadeEntity{
			{
				Pedido:              entity.PedidoEntity{Numero: "PV-002", Cliente: "Loja B", Produto: entity.ProdutoEntity{Codigo: "P001"}, DataEntrega: data("2026-11-15")},
				QuantidadeAProduzir: 5,
				Situacao:            entity.SituacaoPedidoAtendivel,
			},
			{
				Pedido:              entity.PedidoEntity{Numero: "PV-001", Cliente: "Loja A", Produto: entity.ProdutoEntity{Codigo: "P001"}, DataEntrega: data("2026-11-20")},
				QuantidadeAProduzir: 5,
				Situacao:            entity.SituacaoPedidoFaltaMaterial,
				MateriaisEmFalta:    []entity.MaterialEmFaltaEntity{{Material: quadro, Falta: 2}},
			},
		},
		Materiais: []entity.MaterialNecessarioEntity{{Material: quadro, Necessario: 10, SaldoLivre: 8, Saldo: -2, Situacao: entity.SituacaoFalta}},
	}

	esperado := dto.NecessidadesDTO{
		Resumo: dto.ResumoNecessidadesDTO{ItensCalculados: 1, ItensEmFalta: 1, PedidosAtendiveis: 1, PedidosTotal: 2},
		Pedidos: []dto.PedidoNecessidadeDTO{
			{Numero: "PV-002", Cliente: "Loja B", Produto: "P001", QuantidadeAProduzir: 5, DataEntrega: "2026-11-15",
				Situacao: "atendivel", MateriaisEmFalta: []dto.MaterialEmFaltaDTO{}},
			{Numero: "PV-001", Cliente: "Loja A", Produto: "P001", QuantidadeAProduzir: 5, DataEntrega: "2026-11-20",
				Situacao: "falta_material", MateriaisEmFalta: []dto.MaterialEmFaltaDTO{{Material: "M001", Falta: 2}}},
		},
		Materiais: []dto.MaterialNecessarioDTO{
			{Codigo: "M001", Descricao: "Quadro", UnidadeMedida: "UN", Necessario: 10, SaldoLivre: 8, Saldo: -2, Situacao: "falta"},
		},
	}
	if got := ToNecessidadesDTO(n); !reflect.DeepEqual(got, esperado) {
		t.Fatalf("ToNecessidadesDTO =\n%+v\nesperado\n%+v", got, esperado)
	}
}

func TestToNecessidadesDTOVazio(t *testing.T) {
	got := ToNecessidadesDTO(entity.NecessidadesEntity{})
	if got.Pedidos == nil || got.Materiais == nil {
		t.Fatalf("listas vazias devem ser [] (não nil): %+v", got)
	}
}
