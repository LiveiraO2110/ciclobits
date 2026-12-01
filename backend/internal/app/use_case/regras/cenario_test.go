package regras

import (
	"reflect"
	"testing"
	"time"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/testutil"
)

func montarPadrao(t *testing.T) *Cenario {
	t.Helper()
	d := testutil.NovoCenarioPadrao()
	return MontarCenario(testutil.Referencia, d.Pedidos, d.Ordens, d.Estruturas, d.Estoque)
}

func ordemDoCenario(t *testing.T, c *Cenario, numero string) entity.OrdemProducaoEntity {
	t.Helper()
	o, ok := c.Ordem(numero)
	if !ok {
		t.Fatalf("ordem %s não encontrada no cenário", numero)
	}
	return o
}

func TestMontarCenarioCamposBasicos(t *testing.T) {
	c := montarPadrao(t)
	if !c.Referencia.Equal(testutil.Referencia) {
		t.Fatalf("Referencia = %v", c.Referencia)
	}
	if len(c.Pedidos) != 3 || len(c.Ordens) != 4 {
		t.Fatalf("esperava 3 pedidos e 4 ordens, veio %d e %d", len(c.Pedidos), len(c.Ordens))
	}
	if _, ok := c.Ordem("OP-9999"); ok {
		t.Fatal("ordem inexistente não deveria ser encontrada")
	}
}

func TestCenarioAtrasada(t *testing.T) {
	c := montarPadrao(t)
	casos := map[string]bool{
		"OP-0001": true,  // aberta e fim (10/11) antes da referência (11/11)
		"OP-0002": false, // fim no futuro
		"OP-0003": false,
		"OP-0004": false, // concluída não fica atrasada mesmo com fim no passado
	}
	for numero, esperado := range casos {
		if got := ordemDoCenario(t, c, numero).Atrasada; got != esperado {
			t.Errorf("%s: Atrasada = %v, esperado %v", numero, got, esperado)
		}
	}
}

func TestCenarioAtrasadaNoLimite(t *testing.T) {
	// Fim previsto igual à data de referência ainda não está atrasada.
	d := testutil.NovoCenarioPadrao()
	d.Ordens[0].DataFimPrevista = testutil.Referencia
	c := MontarCenario(testutil.Referencia, d.Pedidos, d.Ordens, d.Estruturas, d.Estoque)
	if ordemDoCenario(t, c, "OP-0001").Atrasada {
		t.Fatal("ordem com fim igual à referência não deveria estar atrasada")
	}
	// Cancelada com fim no passado também não.
	d.Ordens[0].DataFimPrevista = testutil.Data("2026-11-01")
	d.Ordens[0].Status = model.OrdemProducaoCancelada
	c = MontarCenario(testutil.Referencia, d.Pedidos, d.Ordens, d.Estruturas, d.Estoque)
	if ordemDoCenario(t, c, "OP-0001").Atrasada {
		t.Fatal("ordem cancelada não deveria estar atrasada")
	}
}

func TestCenarioDiasDeFolga(t *testing.T) {
	c := montarPadrao(t)
	casos := map[string]*int{
		"OP-0001": testutil.Ptr(5),  // fim 10/11, entrega 15/11
		"OP-0002": testutil.Ptr(-2), // fim 22/11, entrega 20/11
		"OP-0003": nil,              // ordem para estoque
		"OP-0004": testutil.Ptr(9),  // fim 01/11, entrega 10/11
	}
	for numero, esperado := range casos {
		got := ordemDoCenario(t, c, numero).DiasDeFolga
		if !reflect.DeepEqual(got, esperado) {
			t.Errorf("%s: DiasDeFolga = %v, esperado %v", numero, deref(got), deref(esperado))
		}
	}
}

func TestCenarioDiasDeFolgaSemPedidoCarregado(t *testing.T) {
	// Sem Preload do pedido não há data de entrega: dias_de_folga fica nulo.
	d := testutil.NovoCenarioPadrao()
	d.Ordens[0].Pedido = nil
	c := MontarCenario(testutil.Referencia, d.Pedidos, d.Ordens, d.Estruturas, d.Estoque)
	if folga := ordemDoCenario(t, c, "OP-0001").DiasDeFolga; folga != nil {
		t.Fatalf("DiasDeFolga = %d, esperado nil", *folga)
	}
}

func TestCenarioQuantidadeAProduzir(t *testing.T) {
	c := montarPadrao(t)
	casos := map[string]int{
		"PV-001": 5, // nada produzido
		"PV-002": 5, // 8 − 3 produzidas na OP-0001
		"PV-003": 0, // tudo produzido
	}
	for _, p := range c.Pedidos {
		if got := c.QuantidadeAProduzir(p); got != casos[p.Numero] {
			t.Errorf("%s: QuantidadeAProduzir = %d, esperado %d", p.Numero, got, casos[p.Numero])
		}
	}
	// Produção acima do pedido não fica negativa.
	if got := c.QuantidadeAProduzir(entity.PedidoEntity{Numero: "PV-003", Quantidade: 10}); got != 0 {
		t.Errorf("QuantidadeAProduzir com excesso = %d, esperado 0", got)
	}
}

func TestCenarioReservaPorDataDeEntregaMaisProxima(t *testing.T) {
	c := montarPadrao(t)

	// PV-002 (entrega 15/11) reserva primeiro, mesmo vindo depois na lista.
	if f := c.FaltasDoPedido("PV-002"); len(f) != 0 {
		t.Fatalf("PV-002 não deveria ter faltas, veio %+v", f)
	}
	// PV-001 (entrega 20/11) fica com o que sobrou: faltam 2 un de M001.
	faltasPV1 := c.FaltasDoPedido("PV-001")
	if len(faltasPV1) != 1 || faltasPV1[0].Material.Codigo != "M001" || faltasPV1[0].Quantidade != 2 {
		t.Fatalf("faltas do PV-001 = %+v, esperado 2 de M001", faltasPV1)
	}
	// Pedido atendido não tem demanda.
	if f := c.FaltasDoPedido("PV-003"); len(f) != 0 {
		t.Fatalf("PV-003 não deveria ter faltas, veio %+v", f)
	}
}

func TestCenarioFaltasDaOrdem(t *testing.T) {
	c := montarPadrao(t)

	// Ordem para estoque tem faltas próprias (é atendida por último: prazo 30/11).
	op3 := ordemDoCenario(t, c, "OP-0003")
	esperado := []Falta{
		{Material: mapperMaterial(testutil.MaterialM001), Quantidade: 4},
		{Material: mapperMaterial(testutil.MaterialM002), Quantidade: 2.8},
	}
	if got := c.FaltasDaOrdem(op3); !reflect.DeepEqual(got, esperado) {
		t.Fatalf("faltas da OP-0003 = %+v, esperado %+v", got, esperado)
	}

	// Ordem vinculada herda as faltas do pedido.
	op2 := ordemDoCenario(t, c, "OP-0002")
	if got := c.FaltasDaOrdem(op2); !reflect.DeepEqual(got, c.FaltasDoPedido("PV-001")) {
		t.Fatalf("OP-0002 deveria herdar as faltas do PV-001, veio %+v", got)
	}

	// Ordem encerrada não tem faltas.
	if got := c.FaltasDaOrdem(ordemDoCenario(t, c, "OP-0004")); got != nil {
		t.Fatalf("ordem concluída não deveria ter faltas, veio %+v", got)
	}
}

func TestCenarioAvisoMaterial(t *testing.T) {
	c := montarPadrao(t)
	casos := map[string]*string{
		"OP-0001": nil,
		"OP-0002": testutil.Ptr("Falta material - Quadro alumínio (2 un)"),
		"OP-0003": testutil.Ptr("Falta material - Quadro alumínio (4 un), Tinta (2.8 l)"),
		"OP-0004": nil,
	}
	for numero, esperado := range casos {
		got := ordemDoCenario(t, c, numero).AvisoMaterial
		if !reflect.DeepEqual(got, esperado) {
			t.Errorf("%s: AvisoMaterial = %v, esperado %v", numero, derefS(got), derefS(esperado))
		}
	}
}

func TestAvisoMaterialEDescreverFaltas(t *testing.T) {
	if AvisoMaterial(nil) != nil {
		t.Fatal("sem faltas o aviso deve ser nil")
	}
	faltas := []Falta{
		{Material: entity.MaterialEntity{Descricao: "Quadro carbono speed", UnidadeMedida: "UN"}, Quantidade: 6},
		{Material: entity.MaterialEntity{Descricao: "Garfo carbono speed", UnidadeMedida: "UN"}, Quantidade: 2},
	}
	if got := DescreverFaltas(faltas); got != "Quadro carbono speed (6 un), Garfo carbono speed (2 un)" {
		t.Fatalf("DescreverFaltas = %q", got)
	}
	if got := *AvisoMaterial(faltas[:1]); got != "Falta material - Quadro carbono speed (6 un)" {
		t.Fatalf("AvisoMaterial = %q", got)
	}
}

func TestPedidoAberto(t *testing.T) {
	casos := map[string]bool{
		model.PedidoPendente:   true,
		model.PedidoEmProducao: true,
		model.PedidoAtendido:   false,
		model.PedidoCancelado:  false,
	}
	for status, esperado := range casos {
		if got := PedidoAberto(entity.PedidoEntity{Status: status}); got != esperado {
			t.Errorf("PedidoAberto(%s) = %v, esperado %v", status, got, esperado)
		}
	}
}

func TestReservarMateriais(t *testing.T) {
	m1 := entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro", UnidadeMedida: "UN"}
	estruturas := map[string][]entity.ComponenteEntity{
		"P001": {{Material: m1, Quantidade: 1}},
	}
	dia := testutil.Data("2026-11-20")

	t.Run("empate de prazo desempata pela chave", func(t *testing.T) {
		demandas := []demanda{
			{chave: "pedido:B", produto: "P001", quantidade: 3, prazo: dia},
			{chave: "pedido:A", produto: "P001", quantidade: 3, prazo: dia},
		}
		faltas := reservarMateriais(demandas, estruturas, map[string]float64{"M001": 4})
		if len(faltas["pedido:A"]) != 0 {
			t.Fatalf("pedido:A deveria ser atendido primeiro, faltas: %+v", faltas["pedido:A"])
		}
		if f := faltas["pedido:B"]; len(f) != 1 || f[0].Quantidade != 2 {
			t.Fatalf("pedido:B deveria ter falta de 2, veio %+v", f)
		}
	})

	t.Run("saldo negativo conta como zero", func(t *testing.T) {
		demandas := []demanda{{chave: "pedido:A", produto: "P001", quantidade: 3, prazo: dia}}
		faltas := reservarMateriais(demandas, estruturas, map[string]float64{"M001": -5})
		if f := faltas["pedido:A"]; len(f) != 1 || f[0].Quantidade != 3 {
			t.Fatalf("falta esperada de 3, veio %+v", f)
		}
	})

	t.Run("material sem estoque falta inteiro", func(t *testing.T) {
		demandas := []demanda{{chave: "pedido:A", produto: "P001", quantidade: 2, prazo: dia}}
		faltas := reservarMateriais(demandas, estruturas, map[string]float64{})
		if f := faltas["pedido:A"]; len(f) != 1 || f[0].Quantidade != 2 {
			t.Fatalf("falta esperada de 2, veio %+v", f)
		}
	})

	t.Run("produto sem estrutura não gera falta", func(t *testing.T) {
		demandas := []demanda{{chave: "pedido:A", produto: "P999", quantidade: 2, prazo: dia}}
		if faltas := reservarMateriais(demandas, estruturas, map[string]float64{}); len(faltas) != 0 {
			t.Fatalf("não deveria haver faltas, veio %+v", faltas)
		}
	})

	t.Run("prazo mais próximo primeiro", func(t *testing.T) {
		demandas := []demanda{
			{chave: "pedido:A", produto: "P001", quantidade: 3, prazo: dia.Add(48 * time.Hour)},
			{chave: "pedido:Z", produto: "P001", quantidade: 3, prazo: dia},
		}
		faltas := reservarMateriais(demandas, estruturas, map[string]float64{"M001": 3})
		if len(faltas["pedido:Z"]) != 0 || len(faltas["pedido:A"]) != 1 {
			t.Fatalf("pedido:Z (prazo menor) deveria ser atendido, faltas: %+v", faltas)
		}
	})
}

func TestMontarLinhaDetalhe(t *testing.T) {
	c := montarPadrao(t)
	linha := entity.LinhaProducaoEntity{Codigo: "L1", Nome: "Linha Urbana", CapacidadeUnDia: 4}
	recursos := []entity.RecursoEntity{{Codigo: "R01", Descricao: "Corte"}, {Codigo: "R02", Descricao: "Solda"}}

	d := MontarLinhaDetalhe(linha, recursos, c)

	if len(d.Etapas) != 2 || d.Etapas[0].Sequencia != 1 || d.Etapas[1].Sequencia != 2 || d.Etapas[1].Recurso.Codigo != "R02" {
		t.Fatalf("etapas mal montadas: %+v", d.Etapas)
	}
	// L1 tem OP-0001, OP-0002 (abertas) e OP-0004 (concluída, listada mas não conta).
	if len(d.Ordens) != 3 {
		t.Fatalf("esperava 3 ordens na L1, veio %d", len(d.Ordens))
	}
	if d.OrdensAtivas != 2 {
		t.Errorf("OrdensAtivas = %d, esperado 2", d.OrdensAtivas)
	}
	if d.UnidadesRestantes != 10 { // 5 + 5
		t.Errorf("UnidadesRestantes = %d, esperado 10", d.UnidadesRestantes)
	}
	if d.CargaDias != 3 { // ceil(10 / 4)
		t.Errorf("CargaDias = %d, esperado 3", d.CargaDias)
	}
}

func TestMontarLinhaDetalheSemRecursosNemOrdens(t *testing.T) {
	d := MontarLinhaDetalhe(entity.LinhaProducaoEntity{Codigo: "L9", CapacidadeUnDia: 5}, nil, &Cenario{})
	if d.Etapas == nil || d.Ordens == nil {
		t.Fatal("etapas e ordens devem ser listas vazias (não nil) para serializar como []")
	}
	if d.OrdensAtivas != 0 || d.UnidadesRestantes != 0 || d.CargaDias != 0 {
		t.Fatalf("linha vazia deveria ter carga zero: %+v", d)
	}
}

func mapperMaterial(m model.Material) entity.MaterialEntity {
	return entity.MaterialEntity{
		Codigo: m.Codigo, Descricao: m.Descricao, Tipo: m.Tipo,
		UnidadeMedida: m.UnidadeMedida, PrazoReposicaoDias: m.PrazoReposicaoDias,
	}
}

func deref(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func derefS(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}
