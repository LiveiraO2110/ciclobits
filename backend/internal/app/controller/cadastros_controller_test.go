package controller

import (
	"errors"
	"net/http"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/testutil"
)

// --- Dashboard --- //

func TestDashboardObter(t *testing.T) {
	m := &mockDashboard{dash: entity.DashboardEntity{
		DataReferencia: testutil.Referencia,
		Kpis:           entity.KpisDashboardEntity{PedidosPendentes: 2, UnidadesAProduzir: 10, PercentualProduzido: 17},
		Alertas: []entity.AlertaDashboardEntity{
			{Tipo: entity.AlertaOrdemAtrasada, Mensagem: "OP-0001 está atrasada", Detalhe: "d", Referencia: "OP-0001"},
		},
		CargaLinhas: []entity.LinhaDetalheEntity{
			{Linha: entity.LinhaProducaoEntity{Codigo: "L1", Nome: "Urbana", CapacidadeUnDia: 10}, CargaDias: 3, OrdensAtivas: 2},
		},
	}}
	w := executar(t, http.MethodGet, "/dashboard", "/dashboard", "", NewDashboardController(m).Obter)
	exigirStatus(t, w, http.StatusOK)

	corpo := objeto(t, w)
	exigirChaves(t, corpo, "data_referencia", "kpis", "alertas", "carga_linhas")
	if corpo["data_referencia"] != "2026-11-11" {
		t.Fatalf("data_referencia = %v", corpo["data_referencia"])
	}
	kpis := corpo["kpis"].(map[string]any)
	exigirChaves(t, kpis, "pedidos_pendentes", "unidades_a_produzir", "ordens_em_andamento", "ordens_ativas",
		"percentual_produzido", "ordens_atrasadas", "ordens_fora_do_prazo", "materiais_em_falta", "pedidos_afetados")
	if kpis["pedidos_pendentes"] != 2.0 || kpis["percentual_produzido"] != 17.0 {
		t.Fatalf("kpis = %v", kpis)
	}
	alerta := corpo["alertas"].([]any)[0].(map[string]any)
	exigirChaves(t, alerta, "tipo", "mensagem", "detalhe", "referencia")
	if alerta["tipo"] != "ordem_atrasada" {
		t.Fatalf("alerta = %v", alerta)
	}
	carga := corpo["carga_linhas"].([]any)[0].(map[string]any)
	exigirChaves(t, carga, "linha", "nome", "carga_dias", "ordens_ativas", "capacidade_un_dia")
	if carga["linha"] != "L1" || carga["carga_dias"] != 3.0 {
		t.Fatalf("carga = %v", carga)
	}
}

func TestDashboardVazioSerializaListasVazias(t *testing.T) {
	w := executar(t, http.MethodGet, "/dashboard", "/dashboard", "", NewDashboardController(&mockDashboard{}).Obter)
	exigirStatus(t, w, http.StatusOK)
	corpo := objeto(t, w)
	if l, ok := corpo["alertas"].([]any); !ok || len(l) != 0 {
		t.Fatalf("alertas deveria ser [], veio %v", corpo["alertas"])
	}
	if l, ok := corpo["carga_linhas"].([]any); !ok || len(l) != 0 {
		t.Fatalf("carga_linhas deveria ser [], veio %v", corpo["carga_linhas"])
	}
}

func TestDashboardErro(t *testing.T) {
	w := executar(t, http.MethodGet, "/dashboard", "/dashboard", "", NewDashboardController(&mockDashboard{err: errors.New("x")}).Obter)
	exigirErroJSON(t, w, http.StatusInternalServerError, "ERRO_INTERNO")
}

// --- Linhas de produção --- //

func linhaDetalhe() entity.LinhaDetalheEntity {
	return entity.LinhaDetalheEntity{
		Linha:             entity.LinhaProducaoEntity{Codigo: "L1", Nome: "Urbana", Responsavel: "Ana", CapacidadeUnDia: 10},
		OrdensAtivas:      2,
		UnidadesRestantes: 10,
		CargaDias:         1,
		Etapas:            []entity.EtapaLinhaEntity{{Sequencia: 1, Recurso: entity.RecursoEntity{Codigo: "R01", Descricao: "Corte"}}},
		Ordens:            []entity.OrdemProducaoEntity{ordemExemplo()},
	}
}

func TestLinhasListar(t *testing.T) {
	ctrl := NewLinhaProducaoController(&mockLinhas{linhas: []entity.LinhaDetalheEntity{linhaDetalhe()}}, &mockLinha{})
	w := executar(t, http.MethodGet, "/linhas-producao", "/linhas-producao", "", ctrl.Listar)
	exigirStatus(t, w, http.StatusOK)

	l := lista(t, w)
	if len(l) != 1 {
		t.Fatalf("esperava 1 linha, veio %d", len(l))
	}
	exigirChaves(t, l[0], "codigo", "nome", "responsavel", "capacidade_un_dia", "ordens_ativas",
		"unidades_restantes", "carga_dias", "etapas", "ordens")
	etapa := l[0]["etapas"].([]any)[0].(map[string]any)
	exigirChaves(t, etapa, "sequencia", "recurso", "descricao")
	if etapa["recurso"] != "R01" {
		t.Fatalf("etapa = %v", etapa)
	}
	ordem := l[0]["ordens"].([]any)[0].(map[string]any)
	if ordem["numero"] != "OP-0001" {
		t.Fatalf("ordem = %v", ordem)
	}
}

func TestLinhasListarVazioRetornaLista(t *testing.T) {
	ctrl := NewLinhaProducaoController(&mockLinhas{}, &mockLinha{})
	w := executar(t, http.MethodGet, "/linhas-producao", "/linhas-producao", "", ctrl.Listar)
	exigirStatus(t, w, http.StatusOK)
	if w.Body.String() != "[]" {
		t.Fatalf("corpo = %s, esperado []", w.Body.String())
	}
}

func TestLinhasListarErro(t *testing.T) {
	ctrl := NewLinhaProducaoController(&mockLinhas{err: errors.New("x")}, &mockLinha{})
	w := executar(t, http.MethodGet, "/linhas-producao", "/linhas-producao", "", ctrl.Listar)
	exigirErroJSON(t, w, http.StatusInternalServerError, "ERRO_INTERNO")
}

func TestLinhaObter(t *testing.T) {
	m := &mockLinha{linha: linhaDetalhe()}
	ctrl := NewLinhaProducaoController(&mockLinhas{}, m)
	w := executar(t, http.MethodGet, "/linhas-producao/:codigo", "/linhas-producao/L1", "", ctrl.Obter)
	exigirStatus(t, w, http.StatusOK)
	if m.recebido != "L1" {
		t.Fatalf("código repassado = %q", m.recebido)
	}
	if objeto(t, w)["codigo"] != "L1" {
		t.Fatalf("corpo = %s", w.Body.String())
	}
}

func TestLinhaObterNaoEncontrada(t *testing.T) {
	m := &mockLinha{err: erro.NaoEncontrado("LINHA_NAO_ENCONTRADA", "Linha de produção L9 não encontrada.")}
	ctrl := NewLinhaProducaoController(&mockLinhas{}, m)
	w := executar(t, http.MethodGet, "/linhas-producao/:codigo", "/linhas-producao/L9", "", ctrl.Obter)
	exigirErroJSON(t, w, http.StatusNotFound, "LINHA_NAO_ENCONTRADA")
}

// --- Materiais --- //

func TestMateriaisListar(t *testing.T) {
	m := &mockMateriais{materiais: []entity.MaterialEntity{
		{Codigo: "M001", Descricao: "Quadro", Tipo: "componente", UnidadeMedida: "UN", PrazoReposicaoDias: testutil.Ptr[int16](7)},
		{Codigo: "M002", Descricao: "Tinta", Tipo: "materia_prima", UnidadeMedida: "L"},
	}}
	w := executar(t, http.MethodGet, "/materiais", "/materiais", "", NewMaterialController(m).Listar)
	exigirStatus(t, w, http.StatusOK)
	l := lista(t, w)
	if len(l) != 2 {
		t.Fatalf("esperava 2 materiais, veio %d", len(l))
	}
	exigirChaves(t, l[0], "codigo", "descricao", "tipo", "unidade_medida", "prazo_reposicao_dias")
	if l[0]["prazo_reposicao_dias"] != 7.0 || l[1]["prazo_reposicao_dias"] != nil {
		t.Fatalf("prazo_reposicao_dias = %v / %v", l[0]["prazo_reposicao_dias"], l[1]["prazo_reposicao_dias"])
	}
}

func TestMateriaisListarVazio(t *testing.T) {
	w := executar(t, http.MethodGet, "/materiais", "/materiais", "", NewMaterialController(&mockMateriais{}).Listar)
	exigirStatus(t, w, http.StatusOK)
	if w.Body.String() != "[]" {
		t.Fatalf("corpo = %s, esperado []", w.Body.String())
	}
}

func TestMateriaisListarErro(t *testing.T) {
	casos := []struct {
		nome   string
		err    error
		status int
		codigo string
	}{
		{"tipo inválido", erro.RequisicaoInvalida("TIPO_INVALIDO", "Tipo de material inválido: x."), http.StatusBadRequest, "TIPO_INVALIDO"},
		{"erro interno", errors.New("falhou"), http.StatusInternalServerError, "ERRO_INTERNO"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			w := executar(t, http.MethodGet, "/materiais", "/materiais", "", NewMaterialController(&mockMateriais{err: c.err}).Listar)
			exigirErroJSON(t, w, c.status, c.codigo)
		})
	}
}

func TestMateriaisListarFiltroTipo(t *testing.T) {
	m := &mockMateriais{}
	w := executar(t, http.MethodGet, "/materiais", "/materiais?tipo=embalagem", "", NewMaterialController(m).Listar)
	exigirStatus(t, w, http.StatusOK)
	if m.filtro.Tipo != "embalagem" {
		t.Fatalf("filtro repassado = %+v", m.filtro)
	}
}

// --- Recursos --- //

func TestRecursosListar(t *testing.T) {
	m := &mockRecursos{recursos: []entity.RecursoEntity{
		{Codigo: "R01", Descricao: "Corte", Tipo: "maquina", CapacidadeHorasDia: 8, Status: "disponivel", LinhaProducao: &entity.LinhaProducaoEntity{Codigo: "L1"}},
		{Codigo: "R09", Descricao: "Inspeção", Tipo: "posto", CapacidadeHorasDia: 4.5, Status: "manutencao"},
	}}
	w := executar(t, http.MethodGet, "/recursos", "/recursos", "", NewRecursoController(m).Listar)
	exigirStatus(t, w, http.StatusOK)
	l := lista(t, w)
	if len(l) != 2 {
		t.Fatalf("esperava 2 recursos, veio %d", len(l))
	}
	exigirChaves(t, l[0], "codigo", "descricao", "tipo", "capacidade_horas_dia", "status", "linha")
	if l[0]["linha"] != "L1" || l[1]["linha"] != nil || l[1]["capacidade_horas_dia"] != 4.5 {
		t.Fatalf("recursos = %v", l)
	}
}

func TestRecursosListarVazio(t *testing.T) {
	w := executar(t, http.MethodGet, "/recursos", "/recursos", "", NewRecursoController(&mockRecursos{}).Listar)
	exigirStatus(t, w, http.StatusOK)
	if w.Body.String() != "[]" {
		t.Fatalf("corpo = %s, esperado []", w.Body.String())
	}
}

func TestRecursosListarErro(t *testing.T) {
	w := executar(t, http.MethodGet, "/recursos", "/recursos", "", NewRecursoController(&mockRecursos{err: errors.New("falhou")}).Listar)
	exigirErroJSON(t, w, http.StatusInternalServerError, "ERRO_INTERNO")
}

func TestRecursosListarFiltroLinha(t *testing.T) {
	m := &mockRecursos{}
	w := executar(t, http.MethodGet, "/recursos", "/recursos?linha=L3", "", NewRecursoController(m).Listar)
	exigirStatus(t, w, http.StatusOK)
	if m.filtro.Linha != "L3" {
		t.Fatalf("filtro repassado = %+v", m.filtro)
	}
}
