package usecase

import (
	"errors"
	"reflect"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"
)

func montar(d testutil.DadosCenario) *regras.Cenario {
	return regras.MontarCenario(testutil.Referencia, d.Pedidos, d.Ordens, d.Estruturas, d.Estoque)
}

func linhasPadrao() *mocks.LinhaRepo {
	return &mocks.LinhaRepo{ListarFn: func() ([]model.LinhaProducao, error) {
		return []model.LinhaProducao{testutil.LinhaL1, testutil.LinhaL2}, nil
	}}
}

func TestObterDashboardCenarioPadrao(t *testing.T) {
	uc := NewObterDashboard(linhasPadrao(), &mocks.Cenario{Cenario: montar(testutil.NovoCenarioPadrao())})

	dash, err := uc.Obter()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !dash.DataReferencia.Equal(testutil.Referencia) {
		t.Fatalf("DataReferencia = %v", dash.DataReferencia)
	}

	esperado := entity.KpisDashboardEntity{
		PedidosPendentes:    2,  // PV-001 e PV-002 (PV-003 atendido)
		UnidadesAProduzir:   10, // 5 + 5
		OrdensEmAndamento:   1,  // OP-0001
		OrdensAtivas:        3,  // OP-0001, OP-0002, OP-0003
		PercentualProduzido: 17, // 3 de 17 planejadas (divisão inteira)
		OrdensAtrasadas:     1,  // OP-0001
		OrdensForaDoPrazo:   1,  // OP-0002 (folga −2)
		MateriaisEmFalta:    2,  // M001 (PV-001 e OP-0003) e M002 (OP-0003)
		PedidosAfetados:     1,  // PV-001
	}
	if dash.Kpis != esperado {
		t.Fatalf("KPIs = %+v\nesperado %+v", dash.Kpis, esperado)
	}

	// Ordem dos alertas: atrasadas, fora do prazo, falta de material, pedidos sem ordem.
	alertas := []entity.AlertaDashboardEntity{
		{
			Tipo:       entity.AlertaOrdemAtrasada,
			Mensagem:   "OP-0001 está atrasada",
			Detalhe:    "Conclusão prevista era 2026-11-10 · faltam 5 un de Bicicleta Urbana",
			Referencia: "OP-0001",
		},
		{
			Tipo:       entity.AlertaOrdemForaDoPrazo,
			Mensagem:   "OP-0002 termina depois do prazo do pedido",
			Detalhe:    "Fim previsto 2026-11-22 · entrega do PV-001 em 2026-11-20 (2 dia(s) depois)",
			Referencia: "OP-0002",
		},
		{
			Tipo:       entity.AlertaFaltaMaterial,
			Mensagem:   "PV-001 tem falta de material",
			Detalhe:    "Quadro alumínio (2 un)",
			Referencia: "PV-001",
		},
	}
	if !reflect.DeepEqual(dash.Alertas, alertas) {
		t.Fatalf("alertas = %+v\nesperado %+v", dash.Alertas, alertas)
	}

	if len(dash.CargaLinhas) != 2 {
		t.Fatalf("esperava carga de 2 linhas, veio %d", len(dash.CargaLinhas))
	}
	l1, l2 := dash.CargaLinhas[0], dash.CargaLinhas[1]
	if l1.Linha.Codigo != "L1" || l1.OrdensAtivas != 2 || l1.UnidadesRestantes != 10 || l1.CargaDias != 1 {
		t.Errorf("carga L1 errada: %+v", l1)
	}
	if l2.Linha.Codigo != "L2" || l2.OrdensAtivas != 1 || l2.UnidadesRestantes != 4 || l2.CargaDias != 1 {
		t.Errorf("carga L2 errada: %+v", l2)
	}
}

func TestObterDashboardPedidoSemOrdem(t *testing.T) {
	d := testutil.NovoCenarioPadrao()
	d.Pedidos = append(d.Pedidos, model.Pedido{
		Numero: "PV-004", Cliente: "Loja D", ProdutoCodigo: "P001", Produto: testutil.ProdutoP001, Quantidade: 3,
		DataEntrega: testutil.Data("2026-12-01"), Status: model.PedidoPendente,
	})
	uc := NewObterDashboard(linhasPadrao(), &mocks.Cenario{Cenario: montar(d)})

	dash, err := uc.Obter()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	ultimo := dash.Alertas[len(dash.Alertas)-1]
	esperado := entity.AlertaDashboardEntity{
		Tipo:       entity.AlertaPedidoSemOrdem,
		Mensagem:   "PV-004 não tem ordem de produção",
		Detalhe:    "3 un de Bicicleta Urbana · entrega em 2026-12-01",
		Referencia: "PV-004",
	}
	if ultimo != esperado {
		t.Fatalf("último alerta = %+v\nesperado %+v", ultimo, esperado)
	}
	if dash.Kpis.PedidosPendentes != 3 || dash.Kpis.UnidadesAProduzir != 13 {
		t.Fatalf("KPIs de pedidos errados: %+v", dash.Kpis)
	}
	// PV-004 (entrega 01/12) fica sem M001 e sem parte do M002.
	if dash.Kpis.PedidosAfetados != 2 {
		t.Fatalf("PedidosAfetados = %d, esperado 2", dash.Kpis.PedidosAfetados)
	}
}

func TestObterDashboardPercentualLimitadoA100(t *testing.T) {
	d := testutil.NovoCenarioPadrao()
	d.Ordens = d.Ordens[:1]
	d.Ordens[0].QuantidadeProduzida = 20 // acima do planejado (8), ainda aberta
	uc := NewObterDashboard(&mocks.LinhaRepo{}, &mocks.Cenario{Cenario: montar(d)})

	dash, err := uc.Obter()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if dash.Kpis.PercentualProduzido != 100 {
		t.Fatalf("PercentualProduzido = %d, esperado 100", dash.Kpis.PercentualProduzido)
	}
}

func TestObterDashboardVazio(t *testing.T) {
	uc := NewObterDashboard(&mocks.LinhaRepo{}, &mocks.Cenario{})
	dash, err := uc.Obter()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if dash.Kpis != (entity.KpisDashboardEntity{}) {
		t.Fatalf("KPIs deveriam ser zero: %+v", dash.Kpis)
	}
	if dash.Alertas == nil || len(dash.Alertas) != 0 {
		t.Fatalf("alertas devem ser lista vazia não nil: %v", dash.Alertas)
	}
}

func TestObterDashboardErros(t *testing.T) {
	falha := errors.New("falha no banco")

	t.Run("cenário", func(t *testing.T) {
		linhas := &mocks.LinhaRepo{ListarFn: func() ([]model.LinhaProducao, error) {
			t.Fatal("não deveria listar linhas se o cenário falhou")
			return nil, nil
		}}
		if _, err := NewObterDashboard(linhas, &mocks.Cenario{Err: falha}).Obter(); !errors.Is(err, falha) {
			t.Fatalf("esperava o erro do cenário, veio %v", err)
		}
	})

	t.Run("linhas", func(t *testing.T) {
		linhas := &mocks.LinhaRepo{ListarFn: func() ([]model.LinhaProducao, error) { return nil, falha }}
		if _, err := NewObterDashboard(linhas, &mocks.Cenario{}).Obter(); !errors.Is(err, falha) {
			t.Fatalf("esperava o erro do repositório, veio %v", err)
		}
	})
}
