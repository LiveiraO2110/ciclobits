package controller

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/ordem_producao"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// executar registra o handler em `rota` e dispara a requisição para `url`.
func executar(t *testing.T, metodo, rota, url, corpo string, h gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	r := gin.New()
	r.Handle(metodo, rota, h)
	var body io.Reader
	if corpo != "" {
		body = strings.NewReader(corpo)
	}
	req := httptest.NewRequest(metodo, url, body)
	if corpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func exigirStatus(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status = %d, esperado %d; corpo: %s", w.Code, status, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, esperado application/json", ct)
	}
}

func objeto(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("corpo não é um objeto JSON: %v — %s", err, w.Body.String())
	}
	return m
}

func lista(t *testing.T, w *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	var l []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &l); err != nil {
		t.Fatalf("corpo não é uma lista JSON: %v — %s", err, w.Body.String())
	}
	return l
}

// exigirChaves verifica que o objeto JSON tem exatamente as chaves informadas.
func exigirChaves(t *testing.T, m map[string]any, chaves ...string) {
	t.Helper()
	if len(m) != len(chaves) {
		t.Fatalf("esperava as chaves %v, veio %v", chaves, m)
	}
	for _, c := range chaves {
		if _, ok := m[c]; !ok {
			t.Fatalf("chave %q ausente em %v", c, m)
		}
	}
}

// exigirErroJSON verifica a resposta no schema Erro e devolve os detalhes (campo → mensagem).
func exigirErroJSON(t *testing.T, w *httptest.ResponseRecorder, status int, codigo string) map[string]string {
	t.Helper()
	exigirStatus(t, w, status)
	m := objeto(t, w)
	if m["codigo"] != codigo {
		t.Fatalf("codigo = %v, esperado %s; corpo: %s", m["codigo"], codigo, w.Body.String())
	}
	if msg, ok := m["mensagem"].(string); !ok || msg == "" {
		t.Fatalf("mensagem ausente: %s", w.Body.String())
	}
	for k := range m {
		if k != "codigo" && k != "mensagem" && k != "detalhes" {
			t.Fatalf("chave inesperada %q no schema Erro: %s", k, w.Body.String())
		}
	}
	detalhes := map[string]string{}
	if bruto, ok := m["detalhes"]; ok {
		for _, d := range bruto.([]any) {
			dm := d.(map[string]any)
			detalhes[dm["campo"].(string)] = dm["mensagem"].(string)
		}
	}
	return detalhes
}

// --- Mocks dos use cases --- //

type mockDashboard struct {
	dash entity.DashboardEntity
	err  error
}

func (m *mockDashboard) Obter() (entity.DashboardEntity, error) { return m.dash, m.err }

type mockLinhas struct {
	linhas []entity.LinhaDetalheEntity
	err    error
}

func (m *mockLinhas) Listar() ([]entity.LinhaDetalheEntity, error) { return m.linhas, m.err }

type mockLinha struct {
	linha    entity.LinhaDetalheEntity
	err      error
	recebido string
}

func (m *mockLinha) Obter(codigo string) (entity.LinhaDetalheEntity, error) {
	m.recebido = codigo
	return m.linha, m.err
}

type mockMateriais struct {
	materiais []entity.MaterialEntity
	err       error
	filtro    repository.FiltroMateriais
}

func (m *mockMateriais) Listar(filtro repository.FiltroMateriais) ([]entity.MaterialEntity, error) {
	m.filtro = filtro
	return m.materiais, m.err
}

type mockRecursos struct {
	recursos []entity.RecursoEntity
	err      error
	filtro   repository.FiltroRecursos
}

func (m *mockRecursos) Listar(filtro repository.FiltroRecursos) ([]entity.RecursoEntity, error) {
	m.filtro = filtro
	return m.recursos, m.err
}

type mockProdutos struct {
	produtos []entity.ProdutoEntity
	err      error
	filtro   repository.FiltroProdutos
	chamado  bool
}

func (m *mockProdutos) Listar(filtro repository.FiltroProdutos) ([]entity.ProdutoEntity, error) {
	m.filtro, m.chamado = filtro, true
	return m.produtos, m.err
}

type mockProduto struct {
	produto  entity.ProdutoEntity
	err      error
	recebido string
}

func (m *mockProduto) Buscar(codigo string) (entity.ProdutoEntity, error) {
	m.recebido = codigo
	return m.produto, m.err
}

type mockEstrutura struct {
	estrutura entity.EstruturaProdutoEntity
	err       error
	recebido  string
}

func (m *mockEstrutura) ObterEstrturaProduto(codigo string) (entity.EstruturaProdutoEntity, error) {
	m.recebido = codigo
	return m.estrutura, m.err
}

type mockSimulador struct {
	simulacao  entity.SimulacaoEntity
	err        error
	codigo     string
	quantidade int
	chamado    bool
}

func (m *mockSimulador) Simular(codigo string, quantidade int) (entity.SimulacaoEntity, error) {
	m.chamado, m.codigo, m.quantidade = true, codigo, quantidade
	return m.simulacao, m.err
}

// mockOrdens implementa todos os use cases de ordem usados pelo controller.
type mockOrdens struct {
	ordens       []entity.OrdemProducaoEntity
	ordem        entity.OrdemProducaoEntity
	apontamentos []entity.ApontamentoEntity
	err          error

	chamado     bool
	filtro      repository.FiltroOrdens
	numero      string
	nova        usecase.NovaOrdem
	alteracao   usecase.AlteracaoOrdem
	apontamento usecase.NovoApontamento
}

type (
	ordensListadorMock         struct{ *mockOrdens }
	ordemCriadorMock           struct{ *mockOrdens }
	ordemObtentorMock          struct{ *mockOrdens }
	ordemEditorMock            struct{ *mockOrdens }
	apontamentosListadorMock   struct{ *mockOrdens }
	apontamentoRegistradorMock struct{ *mockOrdens }
)

func (m ordensListadorMock) Listar(f repository.FiltroOrdens) ([]entity.OrdemProducaoEntity, error) {
	m.chamado, m.filtro = true, f
	return m.ordens, m.err
}

func (m ordemCriadorMock) Criar(n usecase.NovaOrdem) (entity.OrdemProducaoEntity, error) {
	m.chamado, m.nova = true, n
	return m.ordem, m.err
}

func (m ordemObtentorMock) Obter(numero string) (entity.OrdemProducaoEntity, error) {
	m.chamado, m.numero = true, numero
	return m.ordem, m.err
}

func (m ordemEditorMock) Editar(numero string, alt usecase.AlteracaoOrdem) (entity.OrdemProducaoEntity, error) {
	m.chamado, m.numero, m.alteracao = true, numero, alt
	return m.ordem, m.err
}

func (m apontamentosListadorMock) Listar(numero string) ([]entity.ApontamentoEntity, error) {
	m.chamado, m.numero = true, numero
	return m.apontamentos, m.err
}

func (m apontamentoRegistradorMock) Registrar(numero string, a usecase.NovoApontamento) (entity.OrdemProducaoEntity, error) {
	m.chamado, m.numero, m.apontamento = true, numero, a
	return m.ordem, m.err
}

func novoControllerOrdens(m *mockOrdens) *OrdemProducaoController {
	return NewOrdemProducaoController(
		ordensListadorMock{m}, ordemCriadorMock{m}, ordemObtentorMock{m},
		ordemEditorMock{m}, apontamentosListadorMock{m}, apontamentoRegistradorMock{m},
	)
}
