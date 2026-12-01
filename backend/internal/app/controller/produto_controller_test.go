package controller

import (
	"errors"
	"net/http"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/testutil"
)

func produtoExemplo() entity.ProdutoEntity {
	return entity.ProdutoEntity{
		Codigo: "P001", Descricao: "Bicicleta Urbana", UnidadeMedida: "UN", LoteMinimo: 2, Ativo: true,
		LinhaProducao: &entity.LinhaProducaoEntity{Codigo: "L1"},
		Categoria:     testutil.Ptr("urbana"),
		Roteiro: []entity.RoteiroEntity{
			{Sequencia: 1, Recurso: entity.RecursoEntity{Codigo: "R01"}, TempoUnitarioMin: 12.5},
			{Sequencia: 2, Recurso: entity.RecursoEntity{Codigo: "R02"}, TempoUnitarioMin: 7.5},
		},
	}
}

type produtoMocks struct {
	listar    *mockProdutos
	buscar    *mockProduto
	estrutura *mockEstrutura
	simular   *mockSimulador
}

func novoControllerProduto() (*ProdutoController, *produtoMocks) {
	m := &produtoMocks{&mockProdutos{}, &mockProduto{}, &mockEstrutura{}, &mockSimulador{}}
	return NewProdutoController(m.listar, m.buscar, m.simular, m.estrutura), m
}

func TestProdutosListar(t *testing.T) {
	ctrl, m := novoControllerProduto()
	m.listar.produtos = []entity.ProdutoEntity{produtoExemplo()}

	w := executar(t, http.MethodGet, "/produtos", "/produtos", "", ctrl.Listar)
	exigirStatus(t, w, http.StatusOK)
	l := lista(t, w)
	if len(l) != 1 {
		t.Fatalf("esperava 1 produto, veio %d", len(l))
	}
	p := l[0]
	exigirChaves(t, p, "codigo", "descricao", "unidade_medida", "lote_minimo", "ativo", "roteiro", "linha",
		"categoria", "descricao_detalhada", "tempo_total_min")
	if p["linha"] != "L1" || p["tempo_total_min"] != 20.0 || p["descricao_detalhada"] != nil || p["categoria"] != "urbana" {
		t.Fatalf("produto = %v", p)
	}
	etapa := p["roteiro"].([]any)[0].(map[string]any)
	exigirChaves(t, etapa, "sequencia", "recurso", "tempo_unitario_min")
}

func TestProdutosListarVazio(t *testing.T) {
	ctrl, _ := novoControllerProduto()
	w := executar(t, http.MethodGet, "/produtos", "/produtos", "", ctrl.Listar)
	exigirStatus(t, w, http.StatusOK)
	if w.Body.String() != "[]" {
		t.Fatalf("corpo = %s, esperado []", w.Body.String())
	}
}

func TestProdutosListarErro(t *testing.T) {
	ctrl, m := novoControllerProduto()
	m.listar.err = errors.New("falhou")
	w := executar(t, http.MethodGet, "/produtos", "/produtos", "", ctrl.Listar)
	exigirErroJSON(t, w, http.StatusInternalServerError, "ERRO_INTERNO")
}

func TestProdutosListarFiltros(t *testing.T) {
	ctrl, m := novoControllerProduto()
	w := executar(t, http.MethodGet, "/produtos", "/produtos?ativo=false&linha=L2", "", ctrl.Listar)
	exigirStatus(t, w, http.StatusOK)
	if m.listar.filtro.Ativo == nil || *m.listar.filtro.Ativo || m.listar.filtro.Linha != "L2" {
		t.Fatalf("filtro repassado = %+v", m.listar.filtro)
	}

	w = executar(t, http.MethodGet, "/produtos", "/produtos", "", ctrl.Listar)
	exigirStatus(t, w, http.StatusOK)
	if m.listar.filtro.Ativo != nil || m.listar.filtro.Linha != "" {
		t.Fatalf("sem query o filtro deveria ser vazio: %+v", m.listar.filtro)
	}
}

func TestProdutosListarAtivoInvalido(t *testing.T) {
	ctrl, m := novoControllerProduto()
	w := executar(t, http.MethodGet, "/produtos", "/produtos?ativo=talvez", "", ctrl.Listar)
	exigirErroJSON(t, w, http.StatusBadRequest, "CAMPOS_INVALIDOS")
	if m.listar.chamado {
		t.Fatal("o use case não deveria ser chamado com filtro inválido")
	}
}

func TestProdutoBuscar(t *testing.T) {
	ctrl, m := novoControllerProduto()
	m.buscar.produto = produtoExemplo()
	w := executar(t, http.MethodGet, "/produtos/:codigo", "/produtos/P001", "", ctrl.BuscarId)
	exigirStatus(t, w, http.StatusOK)
	if m.buscar.recebido != "P001" || objeto(t, w)["codigo"] != "P001" {
		t.Fatalf("código repassado %q, corpo %s", m.buscar.recebido, w.Body.String())
	}
}

func TestProdutoBuscarErro(t *testing.T) {
	casos := []struct {
		nome   string
		err    error
		status int
		codigo string
	}{
		{"não encontrado", erro.NaoEncontrado("PRODUTO_NAO_ENCONTRADO", "Produto P999 não encontrado."), http.StatusNotFound, "PRODUTO_NAO_ENCONTRADO"},
		{"erro interno", errors.New("banco"), http.StatusInternalServerError, "ERRO_INTERNO"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ctrl, m := novoControllerProduto()
			m.buscar.err = c.err
			w := executar(t, http.MethodGet, "/produtos/:codigo", "/produtos/P999", "", ctrl.BuscarId)
			exigirErroJSON(t, w, c.status, c.codigo)
		})
	}
}

func TestProdutoEstrutura(t *testing.T) {
	ctrl, m := novoControllerProduto()
	m.estrutura.estrutura = entity.EstruturaProdutoEntity{
		Produto: produtoExemplo(),
		Componentes: []entity.ComponenteEntity{
			{Material: entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro", UnidadeMedida: "UN"}, Quantidade: 1},
			{Material: entity.MaterialEntity{Codigo: "M002", Descricao: "Tinta", UnidadeMedida: "L"}, Quantidade: 2, PerdaPercentual: testutil.Ptr(10.0),
				SaldoLivre: 12.5, TambemUsadoEm: []string{"P002", "P003"}},
		},
	}
	w := executar(t, http.MethodGet, "/produtos/:codigo/estrutura", "/produtos/P001/estrutura", "", ctrl.BuscarEstrutura)
	exigirStatus(t, w, http.StatusOK)
	if m.estrutura.recebido != "P001" {
		t.Fatalf("código repassado = %q", m.estrutura.recebido)
	}
	corpo := objeto(t, w)
	exigirChaves(t, corpo, "produto", "total_componentes", "componentes")
	if corpo["total_componentes"] != 2.0 {
		t.Fatalf("total_componentes = %v", corpo["total_componentes"])
	}
	comps := corpo["componentes"].([]any)
	c0, c1 := comps[0].(map[string]any), comps[1].(map[string]any)
	exigirChaves(t, c1, "material", "descricao", "unidade_medida", "quantidade", "perda_percentual",
		"total_para_1_un", "saldo_livre", "tambem_usado_em")
	if c0["perda_percentual"] != nil || c0["total_para_1_un"] != 1.0 {
		t.Fatalf("componente sem perda = %v", c0)
	}
	// Uso exclusivo: tambem_usado_em sai como [] (não null).
	if usados, ok := c0["tambem_usado_em"].([]any); !ok || len(usados) != 0 {
		t.Fatalf("tambem_usado_em de uso exclusivo = %v", c0["tambem_usado_em"])
	}
	if c1["perda_percentual"] != 10.0 || c1["total_para_1_un"] != 2.2 || c1["saldo_livre"] != 12.5 {
		t.Fatalf("componente com perda = %v", c1)
	}
	if usados := c1["tambem_usado_em"].([]any); len(usados) != 2 || usados[0] != "P002" || usados[1] != "P003" {
		t.Fatalf("tambem_usado_em = %v", usados)
	}
}

func TestProdutoEstruturaErro(t *testing.T) {
	casos := []struct {
		nome   string
		err    error
		status int
		codigo string
	}{
		{"produto não encontrado", erro.NaoEncontrado("PRODUTO_NAO_ENCONTRADO", "Produto P999 não encontrado."), http.StatusNotFound, "PRODUTO_NAO_ENCONTRADO"},
		{"erro interno", errors.New("banco"), http.StatusInternalServerError, "ERRO_INTERNO"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ctrl, m := novoControllerProduto()
			m.estrutura.err = c.err
			w := executar(t, http.MethodGet, "/produtos/:codigo/estrutura", "/produtos/P999/estrutura", "", ctrl.BuscarEstrutura)
			exigirErroJSON(t, w, c.status, c.codigo)
		})
	}
}

func TestProdutoSimular(t *testing.T) {
	ctrl, m := novoControllerProduto()
	m.simular.simulacao = entity.SimulacaoEntity{
		Produto: produtoExemplo(), Quantidade: 5, SemFaltas: false,
		Componentes: []entity.ComponenteSimuladoEntity{{
			Material:             entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro", UnidadeMedida: "UN"},
			QuantidadePorUnidade: 1, Necessario: 5, SaldoLivre: 3, Situacao: entity.SituacaoFalta,
		}},
	}
	w := executar(t, http.MethodPost, "/produtos/:codigo/simulacao", "/produtos/P001/simulacao", `{"quantidade": 5}`, ctrl.Simular)
	exigirStatus(t, w, http.StatusOK)
	if m.simular.codigo != "P001" || m.simular.quantidade != 5 {
		t.Fatalf("repassado %q / %d", m.simular.codigo, m.simular.quantidade)
	}
	corpo := objeto(t, w)
	exigirChaves(t, corpo, "produto", "quantidade", "lote_minimo", "abaixo_lote_minimo", "sem_faltas", "componentes")
	if corpo["produto"] != "P001" || corpo["lote_minimo"] != 2.0 || corpo["sem_faltas"] != false {
		t.Fatalf("simulação = %v", corpo)
	}
	comp := corpo["componentes"].([]any)[0].(map[string]any)
	exigirChaves(t, comp, "material", "descricao", "unidade_medida", "quantidade_por_unidade", "perda_percentual",
		"necessario", "saldo_livre", "situacao")
	if comp["situacao"] != "falta" {
		t.Fatalf("componente = %v", comp)
	}
}

func TestProdutoSimularRequisicaoInvalida(t *testing.T) {
	casos := []struct {
		nome   string
		corpo  string
		codigo string
		campo  string
	}{
		{"JSON malformado", `{"quantidade": `, "JSON_INVALIDO", ""},
		{"tipo errado", `{"quantidade": "cinco"}`, "JSON_INVALIDO", ""},
		{"sem quantidade", `{}`, "CAMPOS_INVALIDOS", "quantidade"},
		{"quantidade nula", `{"quantidade": null}`, "CAMPOS_INVALIDOS", "quantidade"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ctrl, m := novoControllerProduto()
			w := executar(t, http.MethodPost, "/produtos/:codigo/simulacao", "/produtos/P001/simulacao", c.corpo, ctrl.Simular)
			detalhes := exigirErroJSON(t, w, http.StatusBadRequest, c.codigo)
			if c.campo != "" && detalhes[c.campo] != "obrigatório" {
				t.Fatalf("detalhes = %v", detalhes)
			}
			if m.simular.chamado {
				t.Fatal("não deveria chamar o use case")
			}
		})
	}
}

func TestProdutoSimularErroDoUseCase(t *testing.T) {
	casos := []struct {
		err    error
		status int
		codigo string
	}{
		{erro.NaoEncontrado("PRODUTO_NAO_ENCONTRADO", "x"), http.StatusNotFound, "PRODUTO_NAO_ENCONTRADO"},
		{erro.RequisicaoInvalida("QUANTIDADE_INVALIDA", "x"), http.StatusBadRequest, "QUANTIDADE_INVALIDA"},
		{errors.New("banco"), http.StatusInternalServerError, "ERRO_INTERNO"},
	}
	for _, c := range casos {
		t.Run(c.codigo, func(t *testing.T) {
			ctrl, m := novoControllerProduto()
			m.simular.err = c.err
			w := executar(t, http.MethodPost, "/produtos/:codigo/simulacao", "/produtos/P001/simulacao", `{"quantidade": 0}`, ctrl.Simular)
			exigirErroJSON(t, w, c.status, c.codigo)
		})
	}
}
