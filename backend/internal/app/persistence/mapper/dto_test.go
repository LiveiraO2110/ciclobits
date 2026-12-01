package mapper

// Testes unitários (sem banco) das conversões model ↔ entity e entity → DTO.
// Complementam mapper_test.go, que usa o seed em um SQLite em memória.

import (
	"reflect"
	"testing"
	"time"

	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"

	"github.com/google/uuid"
)

func data(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func ptr[T any](v T) *T { return &v }

func TestFormatarData(t *testing.T) {
	if got := formatarData(time.Date(2026, 11, 11, 15, 30, 0, 0, time.UTC)); got != "2026-11-11" {
		t.Fatalf("formatarData = %q", got)
	}
	if formatarDataOpcional(nil) != nil {
		t.Fatal("data nula deve continuar nula")
	}
	if got := formatarDataOpcional(ptr(data("2026-01-02"))); *got != "2026-01-02" {
		t.Fatalf("formatarDataOpcional = %q", *got)
	}
}

// --- Ordem de produção --- //

func TestToOrdemProducaoDTO(t *testing.T) {
	o := entity.OrdemProducaoEntity{
		Numero:               "OP-0001",
		LinhaProducao:        entity.LinhaProducaoEntity{Codigo: "L1"},
		Produto:              entity.ProdutoEntity{Codigo: "P001", Descricao: "Urbana"},
		Pedido:               &entity.PedidoEntity{Numero: "PV-001", Cliente: "Loja A", DataEntrega: data("2026-11-20")},
		Prioridade:           "alta",
		SequenciaProgramacao: 2,
		QuantidadePlanejada:  8,
		QuantidadeProduzida:  3,
		QuantidadeRefugada:   1,
		DataEmissao:          data("2026-11-01"),
		DataInicioPrevista:   data("2026-11-02"),
		DataFimPrevista:      data("2026-11-10"),
		DataConclusao:        ptr(data("2026-11-09")),
		Status:               "em_producao",
		Observacao:           ptr("obs"),
		Atrasada:             true,
		DiasDeFolga:          ptr(10),
		AvisoMaterial:        ptr("Falta material - X (1 un)"),
	}
	esperado := dto.OrdemProducaoDTO{
		Numero: "OP-0001", Produto: "P001", ProdutoDescricao: "Urbana",
		Pedido: ptr("PV-001"), Cliente: ptr("Loja A"), DataEntregaPedido: ptr("2026-11-20"),
		Prioridade: "alta", Linha: "L1", SequenciaProgramacao: 2,
		QuantidadePlanejada: 8, QuantidadeProduzida: 3, QuantidadeRefugada: 1,
		DataEmissao: "2026-11-01", DataInicioPrevista: "2026-11-02", DataFimPrevista: "2026-11-10",
		DataConclusao: ptr("2026-11-09"), Status: "em_producao", Observacao: ptr("obs"),
		QuantidadeRestante: 5, PercentualProduzido: 37, Atrasada: true, DiasDeFolga: ptr(10),
		AvisoMaterial: ptr("Falta material - X (1 un)"),
	}
	if got := ToOrdemProducaoDTO(o); !reflect.DeepEqual(got, esperado) {
		t.Fatalf("DTO =\n%+v\nesperado\n%+v", got, esperado)
	}
}

func TestToOrdemProducaoDTOCasosLimite(t *testing.T) {
	t.Run("para estoque", func(t *testing.T) {
		d := ToOrdemProducaoDTO(entity.OrdemProducaoEntity{QuantidadePlanejada: 5})
		if d.Pedido != nil || d.Cliente != nil || d.DataEntregaPedido != nil {
			t.Fatalf("ordem sem pedido: %+v", d)
		}
	})
	t.Run("pedido sem preload", func(t *testing.T) {
		d := ToOrdemProducaoDTO(entity.OrdemProducaoEntity{Pedido: &entity.PedidoEntity{Numero: "PV-1"}})
		if *d.Pedido != "PV-1" || d.Cliente != nil || d.DataEntregaPedido != nil {
			t.Fatalf("pedido só com número: %+v", d)
		}
	})
	t.Run("produzido acima do planejado", func(t *testing.T) {
		d := ToOrdemProducaoDTO(entity.OrdemProducaoEntity{QuantidadePlanejada: 5, QuantidadeProduzida: 7})
		if d.QuantidadeRestante != 0 || d.PercentualProduzido != 100 {
			t.Fatalf("restante %d / percentual %d", d.QuantidadeRestante, d.PercentualProduzido)
		}
	})
	t.Run("planejada zero", func(t *testing.T) {
		d := ToOrdemProducaoDTO(entity.OrdemProducaoEntity{})
		if d.QuantidadeRestante != 0 || d.PercentualProduzido != 0 {
			t.Fatalf("restante %d / percentual %d", d.QuantidadeRestante, d.PercentualProduzido)
		}
	})
}

func TestOrdemProducaoModelEntityIdaEVolta(t *testing.T) {
	m := model.OrdemProducao{
		Numero: "OP-0001", LinhaCodigo: "L1", LinhaProducao: model.LinhaProducao{Codigo: "L1", Nome: "Urbana", CapacidadeUnDia: 10},
		ProdutoCodigo: "P001", PedidoNumero: ptr("PV-001"),
		Pedido:     &model.Pedido{Numero: "PV-001", Cliente: "Loja", ProdutoCodigo: "P001", DataEntrega: data("2026-11-20")},
		Prioridade: "alta", SequenciaProgramacao: 1, QuantidadePlanejada: 8, Status: "planejada",
		DataEmissao: data("2026-11-01"), DataFimPrevista: data("2026-11-10"),
	}
	e := ToOrdemProducaoEntity(m)
	if e.LinhaProducao.Nome != "Urbana" || e.Pedido.Cliente != "Loja" || e.Produto.Codigo != "P001" {
		t.Fatalf("entity = %+v", e)
	}
	volta := ToOrdemProducaoModel(e)
	if volta.LinhaCodigo != "L1" || *volta.PedidoNumero != "PV-001" || volta.ProdutoCodigo != "P001" || volta.QuantidadePlanejada != 8 {
		t.Fatalf("model = %+v", volta)
	}
	// Ordem para estoque volta sem pedido.
	if ToOrdemProducaoModel(entity.OrdemProducaoEntity{}).PedidoNumero != nil {
		t.Fatal("ordem sem pedido não deveria ganhar pedido")
	}
}

// --- Produto, roteiro e linha --- //

func TestToProdutoDTO(t *testing.T) {
	p := entity.ProdutoEntity{
		Codigo: "P001", Descricao: "Urbana", UnidadeMedida: "UN", LoteMinimo: 2, Ativo: true,
		LinhaProducao: &entity.LinhaProducaoEntity{Codigo: "L1"},
		Roteiro: []entity.RoteiroEntity{
			{Sequencia: 1, Recurso: entity.RecursoEntity{Codigo: "R01"}, TempoUnitarioMin: 10.5},
			{Sequencia: 2, Recurso: entity.RecursoEntity{Codigo: "R02"}, TempoUnitarioMin: 4.5},
		},
	}
	d := ToProdutoDTO(p)
	if *d.Linha != "L1" || d.TempoTotalMin != 15 || len(d.Roteiro) != 2 || d.Roteiro[1] != (dto.RoteiroDTO{Sequencia: 2, Recurso: "R02", TempoUnitarioMin: 4.5}) {
		t.Fatalf("DTO = %+v", d)
	}

	vazio := ToProdutoDTO(entity.ProdutoEntity{Codigo: "P002"})
	if vazio.Linha != nil || vazio.Roteiro == nil || len(vazio.Roteiro) != 0 || vazio.TempoTotalMin != 0 {
		t.Fatalf("produto sem linha/roteiro = %+v", vazio)
	}
}

func TestProdutoDaFK(t *testing.T) {
	if p := produtoEntityDaFK("P009", model.Produto{}); p.Codigo != "P009" || p.Descricao != "" {
		t.Fatalf("sem preload deve usar só a FK: %+v", p)
	}
	if p := produtoEntityDaFK("P009", model.Produto{Codigo: "P001", Descricao: "X"}); p.Codigo != "P001" || p.Descricao != "X" {
		t.Fatalf("com preload deve usar o model: %+v", p)
	}
}

func TestLinhaOpcional(t *testing.T) {
	if linhaEntityOpcional(nil, &model.LinhaProducao{Codigo: "L1"}) != nil {
		t.Fatal("sem FK a linha deve ser nil")
	}
	if l := linhaEntityOpcional(ptr("L2"), nil); l.Codigo != "L2" || l.Nome != "" {
		t.Fatalf("sem preload deve usar a FK: %+v", l)
	}
	if l := linhaEntityOpcional(ptr("L2"), &model.LinhaProducao{Codigo: "L2", Nome: "Speed"}); l.Nome != "Speed" {
		t.Fatalf("com preload deve usar o model: %+v", l)
	}
	if linhaCodigoOpcional(nil) != nil || *linhaCodigoOpcional(&entity.LinhaProducaoEntity{Codigo: "L1"}) != "L1" {
		t.Fatal("linhaCodigoOpcional errado")
	}
}

func TestLinhaProducao(t *testing.T) {
	e := entity.LinhaProducaoEntity{Codigo: "L1", Nome: "Urbana", Responsavel: "Ana", CapacidadeUnDia: 10}
	if got := ToLinhaProducaoEntity(ToLinhaProducaoModel(e)); got != e {
		t.Fatalf("ida e volta = %+v", got)
	}
	if got := ToLinhaProducaoDTO(e); got != (dto.LinhaProducaoDTO{Codigo: "L1", Nome: "Urbana", Responsavel: "Ana", CapacidadeUnDia: 10}) {
		t.Fatalf("DTO = %+v", got)
	}
}

func TestToLinhaDetalheDTO(t *testing.T) {
	l := entity.LinhaDetalheEntity{
		Linha:             entity.LinhaProducaoEntity{Codigo: "L1", Nome: "Urbana", Responsavel: "Ana", CapacidadeUnDia: 10},
		OrdensAtivas:      2,
		UnidadesRestantes: 15,
		CargaDias:         2,
		Etapas:            []entity.EtapaLinhaEntity{{Sequencia: 1, Recurso: entity.RecursoEntity{Codigo: "R01", Descricao: "Corte"}}},
		Ordens:            []entity.OrdemProducaoEntity{{Numero: "OP-0001"}},
	}
	d := ToLinhaDetalheDTO(l)
	if d.Codigo != "L1" || d.Responsavel != "Ana" || d.OrdensAtivas != 2 || d.UnidadesRestantes != 15 || d.CargaDias != 2 {
		t.Fatalf("DTO = %+v", d)
	}
	if d.Etapas[0] != (dto.EtapaLinhaDTO{Sequencia: 1, Recurso: "R01", Descricao: "Corte"}) || d.Ordens[0].Numero != "OP-0001" {
		t.Fatalf("etapas/ordens = %+v / %+v", d.Etapas, d.Ordens)
	}
	vazia := ToLinhaDetalheDTO(entity.LinhaDetalheEntity{})
	if vazia.Etapas == nil || vazia.Ordens == nil {
		t.Fatal("listas devem ser vazias, não nil")
	}
}

// --- Material, recurso, estoque, pedido, apontamento --- //

func TestMaterial(t *testing.T) {
	e := entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro", Tipo: "componente", UnidadeMedida: "UN", PrazoReposicaoDias: ptr[int16](7)}
	if got := ToMaterialEntity(ToMaterialModel(e)); !reflect.DeepEqual(got, e) {
		t.Fatalf("ida e volta = %+v", got)
	}
	d := ToMaterialDTO(e)
	if d.Codigo != "M001" || *d.PrazoReposicaoDias != 7 || d.Tipo != "componente" {
		t.Fatalf("DTO = %+v", d)
	}
	if m := materialEntityDaFK("M009", model.Material{}); m.Codigo != "M009" || m.Descricao != "" {
		t.Fatalf("sem preload deve usar a FK: %+v", m)
	}
}

func TestRecurso(t *testing.T) {
	e := entity.RecursoEntity{Codigo: "R01", Descricao: "Corte", Tipo: "maquina", CapacidadeHorasDia: 8, Status: "disponivel",
		LinhaProducao: &entity.LinhaProducaoEntity{Codigo: "L1"}}
	m := ToRecursoModel(e)
	if *m.LinhaCodigo != "L1" || m.CapacidadeHorasDia != 8 {
		t.Fatalf("model = %+v", m)
	}
	if got := ToRecursoEntity(m); !reflect.DeepEqual(got, e) {
		t.Fatalf("ida e volta = %+v", got)
	}
	d := ToRecursoDTO(e)
	if *d.Linha != "L1" || d.Status != "disponivel" {
		t.Fatalf("DTO = %+v", d)
	}
	if ToRecursoDTO(entity.RecursoEntity{}).Linha != nil {
		t.Fatal("recurso sem linha deve ter linha nula")
	}
}

func TestEstoque(t *testing.T) {
	id := uuid.New()
	e := entity.EstoqueEntity{
		ID: id, Material: entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro"},
		QuantidadeDisponivel: 10, QuantidadeReservada: 2.5, EstoqueMinimo: 3, DataAtualizacao: data("2026-11-11"),
	}
	m := ToEstoqueModel(e)
	if m.ID != id || m.MaterialCodigo != "M001" || m.QuantidadeReservada != 2.5 {
		t.Fatalf("model = %+v", m)
	}
	volta := ToEstoqueEntity(m)
	if volta.Material.Codigo != "M001" || volta.Material.Descricao != "" || volta.QuantidadeDisponivel != 10 {
		t.Fatalf("entity sem preload = %+v", volta)
	}
	d := ToEstoqueDTO(e)
	esperado := dto.EstoqueDTO{Material: "M001", Descricao: "Quadro", QuantidadeDisponivel: 10, QuantidadeReservada: 2.5,
		EstoqueMinimo: 3, DataAtualizacao: "2026-11-11", SaldoLivre: 7.5}
	if d != esperado {
		t.Fatalf("DTO = %+v", d)
	}
}

func TestPedido(t *testing.T) {
	e := entity.PedidoEntity{
		Numero: "PV-001", Cliente: "Loja", Produto: entity.ProdutoEntity{Codigo: "P001", Descricao: "Urbana"},
		Quantidade: 5, DataPedido: data("2026-11-01"), DataEntrega: data("2026-11-20"), Prioridade: "alta", Status: "pendente",
	}
	m := ToPedidoModel(e)
	if m.ProdutoCodigo != "P001" || m.Quantidade != 5 {
		t.Fatalf("model = %+v", m)
	}
	if volta := ToPedidoEntity(m); volta.Produto.Codigo != "P001" || volta.Cliente != "Loja" || !volta.DataEntrega.Equal(e.DataEntrega) {
		t.Fatalf("entity = %+v", volta)
	}
	esperado := dto.PedidoDTO{Numero: "PV-001", Cliente: "Loja", Produto: "P001", ProdutoDescricao: "Urbana", Quantidade: 5,
		DataPedido: "2026-11-01", DataEntrega: "2026-11-20", Prioridade: "alta", Status: "pendente"}
	if d := ToPedidoDTO(e); d != esperado {
		t.Fatalf("DTO = %+v", d)
	}
}

func TestApontamento(t *testing.T) {
	e := entity.ApontamentoEntity{ID: 3, OrdemProducaoNumero: "OP-0001", Data: data("2026-11-04"), QuantidadeProduzida: 2, QuantidadeRefugada: 1}
	if got := ToApontamentoEntity(ToApontamentoModel(e)); got != e {
		t.Fatalf("ida e volta = %+v", got)
	}
	esperado := dto.ApontamentoDTO{ID: 3, Ordem: "OP-0001", Data: "2026-11-04", QuantidadeProduzida: 2, QuantidadeRefugada: 1}
	if d := ToApontamentoDTO(e); d != esperado {
		t.Fatalf("DTO = %+v", d)
	}
}

// --- Estrutura, simulação e dashboard --- //

func TestEstruturaProduto(t *testing.T) {
	id := uuid.New()
	e := entity.EstruturaProdutoEntity{
		ID:      id,
		Produto: entity.ProdutoEntity{Codigo: "P001"},
		Componentes: []entity.ComponenteEntity{
			{Material: entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro", UnidadeMedida: "UN"}, Quantidade: 1},
			{Material: entity.MaterialEntity{Codigo: "M002", Descricao: "Tinta", UnidadeMedida: "L"}, Quantidade: 2, PerdaPercentual: ptr(10.0)},
		},
	}
	m := ToEstruturaProdutoModel(e)
	if m.ProdutoCodigo != "P001" || len(m.Componentes) != 2 || m.Componentes[1].EstruturaProdutoID != id || m.Componentes[1].MaterialCodigo != "M002" {
		t.Fatalf("model = %+v", m)
	}
	volta := ToEstruturaProdutoEntity(m)
	if volta.Produto.Codigo != "P001" || len(volta.Componentes) != 2 || *volta.Componentes[1].PerdaPercentual != 10 {
		t.Fatalf("entity = %+v", volta)
	}

	d := ToEstruturaProdutoDTO(e)
	if d.Produto.Codigo != "P001" || d.TotalComponentes != 2 {
		t.Fatalf("DTO = %+v", d)
	}
	if d.Componentes[0].TotalPara1Un != 1 || d.Componentes[0].PerdaPercentual != nil {
		t.Fatalf("componente sem perda = %+v", d.Componentes[0])
	}
	c1 := d.Componentes[1]
	if c1.Material != "M002" || c1.Descricao != "Tinta" || c1.UnidadeMedida != "L" || c1.TotalPara1Un != 2.2 {
		t.Fatalf("componente com perda = %+v", c1)
	}
	if vazia := ToEstruturaProdutoDTO(entity.EstruturaProdutoEntity{}); vazia.Componentes == nil || vazia.TotalComponentes != 0 {
		t.Fatalf("estrutura vazia = %+v", vazia)
	}
}

func TestToSimulacaoDTO(t *testing.T) {
	s := entity.SimulacaoEntity{
		Produto: entity.ProdutoEntity{Codigo: "P001", LoteMinimo: 10}, Quantidade: 5, AbaixoLoteMinimo: true, SemFaltas: false,
		Componentes: []entity.ComponenteSimuladoEntity{{
			Material:             entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro", UnidadeMedida: "UN"},
			QuantidadePorUnidade: 1, PerdaPercentual: ptr(5.0), Necessario: 5.25, SaldoLivre: 3, Situacao: "falta",
		}},
	}
	esperado := dto.SimulacaoDTO{
		Produto: "P001", Quantidade: 5, LoteMinimo: 10, AbaixoLoteMinimo: true, SemFaltas: false,
		Componentes: []dto.ComponenteSimuladoDTO{{
			Material: "M001", Descricao: "Quadro", UnidadeMedida: "UN", QuantidadePorUnidade: 1,
			PerdaPercentual: ptr(5.0), Necessario: 5.25, SaldoLivre: 3, Situacao: "falta",
		}},
	}
	if d := ToSimulacaoDTO(s); !reflect.DeepEqual(d, esperado) {
		t.Fatalf("DTO = %+v", d)
	}
	if d := ToSimulacaoDTO(entity.SimulacaoEntity{}); d.Componentes == nil {
		t.Fatal("componentes devem ser lista vazia, não nil")
	}
}

func TestToDashboardDTO(t *testing.T) {
	d := entity.DashboardEntity{
		DataReferencia: data("2026-11-11"),
		Kpis:           entity.KpisDashboardEntity{PedidosPendentes: 1, MateriaisEmFalta: 2},
		Alertas:        []entity.AlertaDashboardEntity{{Tipo: "falta_material", Mensagem: "m", Detalhe: "d", Referencia: "PV-1"}},
		CargaLinhas: []entity.LinhaDetalheEntity{{
			Linha: entity.LinhaProducaoEntity{Codigo: "L1", Nome: "Urbana", CapacidadeUnDia: 10}, CargaDias: 3, OrdensAtivas: 4,
		}},
	}
	esperado := dto.DashboardDTO{
		DataReferencia: "2026-11-11",
		Kpis:           dto.KpisDashboardDTO{PedidosPendentes: 1, MateriaisEmFalta: 2},
		Alertas:        []dto.AlertaDashboardDTO{{Tipo: "falta_material", Mensagem: "m", Detalhe: "d", Referencia: "PV-1"}},
		CargaLinhas:    []dto.CargaLinhaDTO{{Linha: "L1", Nome: "Urbana", CargaDias: 3, OrdensAtivas: 4, CapacidadeUnDia: 10}},
	}
	if got := ToDashboardDTO(d); !reflect.DeepEqual(got, esperado) {
		t.Fatalf("DTO =\n%+v\nesperado\n%+v", got, esperado)
	}
}

func TestEstoqueSaldoLivreArredondado(t *testing.T) {
	// 10.4 − 0.3 em ponto flutuante dá 10.100000000000001.
	d := ToEstoqueDTO(entity.EstoqueEntity{QuantidadeDisponivel: 10.4, QuantidadeReservada: 0.3})
	if d.SaldoLivre != 10.1 {
		t.Fatalf("saldo_livre = %v, esperado 10.1", d.SaldoLivre)
	}
}

func TestComponenteDTOCamposDaEstrutura(t *testing.T) {
	exclusivo := ToComponenteDTO(entity.ComponenteEntity{Material: entity.MaterialEntity{Codigo: "M001"}, Quantidade: 1, SaldoLivre: 4})
	if exclusivo.SaldoLivre != 4 || exclusivo.TambemUsadoEm == nil || len(exclusivo.TambemUsadoEm) != 0 {
		t.Fatalf("componente exclusivo = %+v (tambem_usado_em deve ser [] e não nil)", exclusivo)
	}
	compartilhado := ToComponenteDTO(entity.ComponenteEntity{Quantidade: 0.1, PerdaPercentual: ptr(20.0), TambemUsadoEm: []string{"P002"}})
	if len(compartilhado.TambemUsadoEm) != 1 || compartilhado.TambemUsadoEm[0] != "P002" {
		t.Fatalf("tambem_usado_em = %v", compartilhado.TambemUsadoEm)
	}
	// 0.1 × 1.2 em ponto flutuante dá 0.12000000000000001.
	if compartilhado.TotalPara1Un != 0.12 {
		t.Fatalf("total_para_1_un = %v, esperado 0.12", compartilhado.TotalPara1Un)
	}
}
