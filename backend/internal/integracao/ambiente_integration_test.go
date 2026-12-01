// Package integracao contém os testes de integração da API: router Gin real,
// bootstrap.App real, repositórios reais e banco SQLite em memória carregado
// com a mesma migração e o mesmo seed do projeto.
package integracao

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"ciclobits/data/seed"
	"ciclobits/internal/bootstrap"
	"ciclobits/internal/db"
	"ciclobits/internal/routes"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// dataReferenciaSeed é a data em que o seed foi "fotografado".
const dataReferenciaSeed = "2026-11-11"

const prefixoAPI = "/api/v1"

var contadorBancos atomic.Int64

// ambiente reúne o banco do teste e o handler HTTP da API.
type ambiente struct {
	t       *testing.T
	db      *gorm.DB
	handler http.Handler
}

// novoAmbiente sobe a API completa sobre um SQLite em memória isolado,
// migrado e populado com o seed, com DATA_REFERENCIA fixada na data do seed.
func novoAmbiente(t *testing.T) *ambiente {
	return novoAmbienteNaData(t, dataReferenciaSeed)
}

func novoAmbienteNaData(t *testing.T, dataReferencia string) *ambiente {
	t.Helper()
	t.Setenv("DATA_REFERENCIA", dataReferencia)
	t.Setenv("DB_DSN", "") // garante que nada caia no ciclobits.db local
	gin.SetMode(gin.TestMode)

	nome := fmt.Sprintf("integracao_%d", contadorBancos.Add(1))
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", nome)
	database, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("abrir sqlite em memória: %v", err)
	}
	sqlDB, err := database.DB()
	if err != nil {
		t.Fatalf("obter *sql.DB: %v", err)
	}
	// Uma única conexão mantém o banco em memória vivo e evita "table is locked".
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	if err := db.Migrar(database); err != nil {
		t.Fatalf("migrar: %v", err)
	}
	inseriu, err := seed.Popular(database)
	if err != nil {
		t.Fatalf("popular seed: %v", err)
	}
	if !inseriu {
		t.Fatalf("seed não foi carregado: banco do teste não estava vazio")
	}

	r := gin.New()
	routes.InitRoutes(bootstrap.BuiltApp(database), r)
	return &ambiente{t: t, db: database, handler: r}
}

// resposta é o resultado de uma requisição feita ao handler.
type resposta struct {
	t      *testing.T
	metodo string
	path   string
	Status int
	Corpo  []byte
	Header http.Header
}

// requisitar envia a requisição; corpo pode ser nil, string (JSON cru) ou qualquer valor serializável.
func (a *ambiente) requisitar(metodo, caminho string, corpo any) *resposta {
	a.t.Helper()
	var leitor io.Reader
	switch c := corpo.(type) {
	case nil:
	case string:
		leitor = strings.NewReader(c)
	default:
		b, err := json.Marshal(c)
		if err != nil {
			a.t.Fatalf("serializar corpo: %v", err)
		}
		leitor = bytes.NewReader(b)
	}
	req := httptest.NewRequest(metodo, prefixoAPI+caminho, leitor)
	if leitor != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return &resposta{t: a.t, metodo: metodo, path: caminho, Status: rec.Code, Corpo: rec.Body.Bytes(), Header: rec.Header()}
}

func (a *ambiente) get(caminho string) *resposta {
	a.t.Helper()
	return a.requisitar("GET", caminho, nil)
}
func (a *ambiente) post(caminho string, corpo any) *resposta {
	a.t.Helper()
	return a.requisitar("POST", caminho, corpo)
}
func (a *ambiente) patch(caminho string, corpo any) *resposta {
	a.t.Helper()
	return a.requisitar("PATCH", caminho, corpo)
}

// exec roda SQL direto no banco do teste (fixtures).
func (a *ambiente) exec(sql string, args ...any) {
	a.t.Helper()
	if err := a.db.Exec(sql, args...).Error; err != nil {
		a.t.Fatalf("exec %q: %v", sql, err)
	}
}

// exigirStatus falha o teste se o status não for o esperado.
func (r *resposta) exigirStatus(esperado int) *resposta {
	r.t.Helper()
	if r.Status != esperado {
		r.t.Fatalf("%s %s: status %d, esperado %d; corpo: %s", r.metodo, r.path, r.Status, esperado, r.Corpo)
	}
	return r
}

// decodificar faz o unmarshal do corpo em destino.
func (r *resposta) decodificar(destino any) {
	r.t.Helper()
	if err := json.Unmarshal(r.Corpo, destino); err != nil {
		r.t.Fatalf("%s %s: corpo não é JSON válido para %T: %v; corpo: %s", r.metodo, r.path, destino, err, r.Corpo)
	}
}

func (r *resposta) objeto() map[string]any {
	r.t.Helper()
	var m map[string]any
	r.decodificar(&m)
	return m
}

func (r *resposta) lista() []map[string]any {
	r.t.Helper()
	var l []map[string]any
	r.decodificar(&l)
	return l
}

// exigirErro confere status e o schema Erro (codigo e mensagem obrigatórios).
func (r *resposta) exigirErro(status int, codigo string) erroResp {
	r.t.Helper()
	r.exigirStatus(status)
	if ct := r.contentType(); !strings.HasPrefix(ct, "application/json") {
		r.t.Fatalf("%s %s: Content-Type %q, esperado application/json", r.metodo, r.path, ct)
	}
	obj := r.objeto()
	for chave := range obj {
		if chave != "codigo" && chave != "mensagem" && chave != "detalhes" {
			r.t.Errorf("%s %s: campo %q fora do schema Erro; corpo: %s", r.metodo, r.path, chave, r.Corpo)
		}
	}
	var e erroResp
	r.decodificar(&e)
	if e.Codigo == "" || e.Mensagem == "" {
		r.t.Fatalf("%s %s: schema Erro sem codigo/mensagem: %s", r.metodo, r.path, r.Corpo)
	}
	if codigo != "" && e.Codigo != codigo {
		r.t.Fatalf("%s %s: codigo %q, esperado %q; corpo: %s", r.metodo, r.path, e.Codigo, codigo, r.Corpo)
	}
	return e
}

func (r *resposta) contentType() string { return r.Header.Get("Content-Type") }

// ---------- Schemas de resposta (espelham o openapi, independentes dos DTOs) ----------

type erroResp struct {
	Codigo   string `json:"codigo"`
	Mensagem string `json:"mensagem"`
	Detalhes []struct {
		Campo    string `json:"campo"`
		Mensagem string `json:"mensagem"`
	} `json:"detalhes"`
}

func (e erroResp) campos() []string {
	var c []string
	for _, d := range e.Detalhes {
		c = append(c, d.Campo)
	}
	sort.Strings(c)
	return c
}

type ordemResp struct {
	Numero               string  `json:"numero"`
	Produto              string  `json:"produto"`
	ProdutoDescricao     string  `json:"produto_descricao"`
	Pedido               *string `json:"pedido"`
	Cliente              *string `json:"cliente"`
	DataEntregaPedido    *string `json:"data_entrega_pedido"`
	Prioridade           string  `json:"prioridade"`
	Linha                string  `json:"linha"`
	SequenciaProgramacao int     `json:"sequencia_programacao"`
	QuantidadePlanejada  int     `json:"quantidade_planejada"`
	QuantidadeProduzida  int     `json:"quantidade_produzida"`
	QuantidadeRefugada   int     `json:"quantidade_refugada"`
	DataEmissao          string  `json:"data_emissao"`
	DataInicioPrevista   string  `json:"data_inicio_prevista"`
	DataFimPrevista      string  `json:"data_fim_prevista"`
	DataConclusao        *string `json:"data_conclusao"`
	Status               string  `json:"status"`
	Observacao           *string `json:"observacao"`
	QuantidadeRestante   int     `json:"quantidade_restante"`
	PercentualProduzido  int     `json:"percentual_produzido"`
	Atrasada             bool    `json:"atrasada"`
	DiasDeFolga          *int    `json:"dias_de_folga"`
	AvisoMaterial        *string `json:"aviso_material"`
}

var camposOrdem = []string{
	"numero", "produto", "produto_descricao", "pedido", "cliente", "data_entrega_pedido",
	"prioridade", "linha", "sequencia_programacao", "quantidade_planejada", "quantidade_produzida",
	"quantidade_refugada", "data_emissao", "data_inicio_prevista", "data_fim_prevista", "data_conclusao",
	"status", "observacao", "quantidade_restante", "percentual_produzido", "atrasada", "dias_de_folga",
	"aviso_material",
}

type apontamentoResp struct {
	ID                  int    `json:"id"`
	Ordem               string `json:"ordem"`
	Data                string `json:"data"`
	QuantidadeProduzida int    `json:"quantidade_produzida"`
	QuantidadeRefugada  int    `json:"quantidade_refugada"`
}

type linhaDetalheResp struct {
	Codigo            string  `json:"codigo"`
	Nome              string  `json:"nome"`
	Responsavel       string  `json:"responsavel"`
	CapacidadeUnDia   float64 `json:"capacidade_un_dia"`
	OrdensAtivas      int     `json:"ordens_ativas"`
	UnidadesRestantes int     `json:"unidades_restantes"`
	CargaDias         int     `json:"carga_dias"`
	Etapas            []struct {
		Sequencia int    `json:"sequencia"`
		Recurso   string `json:"recurso"`
		Descricao string `json:"descricao"`
	} `json:"etapas"`
	Ordens []ordemResp `json:"ordens"`
}

type dashboardResp struct {
	DataReferencia string `json:"data_referencia"`
	Kpis           struct {
		PedidosPendentes    int `json:"pedidos_pendentes"`
		UnidadesAProduzir   int `json:"unidades_a_produzir"`
		OrdensEmAndamento   int `json:"ordens_em_andamento"`
		OrdensAtivas        int `json:"ordens_ativas"`
		PercentualProduzido int `json:"percentual_produzido"`
		OrdensAtrasadas     int `json:"ordens_atrasadas"`
		OrdensForaDoPrazo   int `json:"ordens_fora_do_prazo"`
		MateriaisEmFalta    int `json:"materiais_em_falta"`
		PedidosAfetados     int `json:"pedidos_afetados"`
	} `json:"kpis"`
	Alertas []struct {
		Tipo       string `json:"tipo"`
		Mensagem   string `json:"mensagem"`
		Detalhe    string `json:"detalhe"`
		Referencia string `json:"referencia"`
	} `json:"alertas"`
	CargaLinhas []struct {
		Linha           string  `json:"linha"`
		Nome            string  `json:"nome"`
		CargaDias       int     `json:"carga_dias"`
		OrdensAtivas    int     `json:"ordens_ativas"`
		CapacidadeUnDia float64 `json:"capacidade_un_dia"`
	} `json:"carga_linhas"`
}

type produtoResp struct {
	Codigo             string  `json:"codigo"`
	Descricao          string  `json:"descricao"`
	UnidadeMedida      string  `json:"unidade_medida"`
	LoteMinimo         int     `json:"lote_minimo"`
	Ativo              bool    `json:"ativo"`
	Linha              *string `json:"linha"`
	Categoria          *string `json:"categoria"`
	DescricaoDetalhada *string `json:"descricao_detalhada"`
	TempoTotalMin      float64 `json:"tempo_total_min"`
	Roteiro            []struct {
		Sequencia        int     `json:"sequencia"`
		Recurso          string  `json:"recurso"`
		TempoUnitarioMin float64 `json:"tempo_unitario_min"`
	} `json:"roteiro"`
}

type simulacaoResp struct {
	Produto          string `json:"produto"`
	Quantidade       int    `json:"quantidade"`
	LoteMinimo       int    `json:"lote_minimo"`
	AbaixoLoteMinimo bool   `json:"abaixo_lote_minimo"`
	SemFaltas        bool   `json:"sem_faltas"`
	Componentes      []struct {
		Material             string   `json:"material"`
		Descricao            string   `json:"descricao"`
		UnidadeMedida        string   `json:"unidade_medida"`
		QuantidadePorUnidade float64  `json:"quantidade_por_unidade"`
		PerdaPercentual      *float64 `json:"perda_percentual"`
		Necessario           float64  `json:"necessario"`
		SaldoLivre           float64  `json:"saldo_livre"`
		Situacao             string   `json:"situacao"`
	} `json:"componentes"`
}

// ---------- Asserções auxiliares ----------

// exigirChaves confere que o objeto JSON tem exatamente as chaves esperadas.
func exigirChaves(t *testing.T, contexto string, obj map[string]any, esperadas ...string) {
	t.Helper()
	faltando, sobrando := diferencaChaves(obj, esperadas)
	if len(faltando) > 0 || len(sobrando) > 0 {
		t.Errorf("%s: chaves faltando %v, inesperadas %v", contexto, faltando, sobrando)
	}
}

func diferencaChaves(obj map[string]any, esperadas []string) (faltando, sobrando []string) {
	set := map[string]bool{}
	for _, e := range esperadas {
		set[e] = true
		if _, ok := obj[e]; !ok {
			faltando = append(faltando, e)
		}
	}
	for k := range obj {
		if !set[k] {
			sobrando = append(sobrando, k)
		}
	}
	sort.Strings(faltando)
	sort.Strings(sobrando)
	return
}

func igual[T comparable](t *testing.T, contexto string, obtido, esperado T) {
	t.Helper()
	if obtido != esperado {
		t.Errorf("%s: obtido %v, esperado %v", contexto, obtido, esperado)
	}
}

func quaseIgual(t *testing.T, contexto string, obtido, esperado float64) {
	t.Helper()
	if math.Abs(obtido-esperado) > 1e-9 {
		t.Errorf("%s: obtido %v, esperado %v", contexto, obtido, esperado)
	}
}

func ptrIgual[T comparable](t *testing.T, contexto string, obtido *T, esperado *T) {
	t.Helper()
	switch {
	case obtido == nil && esperado == nil:
	case obtido == nil || esperado == nil:
		t.Errorf("%s: obtido %v, esperado %v", contexto, deref(obtido), deref(esperado))
	case *obtido != *esperado:
		t.Errorf("%s: obtido %v, esperado %v", contexto, *obtido, *esperado)
	}
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func ptr[T any](v T) *T { return &v }

func numeros(ordens []ordemResp) []string {
	n := make([]string, 0, len(ordens))
	for _, o := range ordens {
		n = append(n, o.Numero)
	}
	return n
}

func igualSlice[T comparable](t *testing.T, contexto string, obtido, esperado []T) {
	t.Helper()
	if len(obtido) != len(esperado) {
		t.Errorf("%s: obtido %v, esperado %v", contexto, obtido, esperado)
		return
	}
	for i := range obtido {
		if obtido[i] != esperado[i] {
			t.Errorf("%s: obtido %v, esperado %v", contexto, obtido, esperado)
			return
		}
	}
}

func igualProfundo(t *testing.T, contexto string, obtido, esperado any) {
	t.Helper()
	if !reflect.DeepEqual(obtido, esperado) {
		ob, _ := json.Marshal(obtido)
		es, _ := json.Marshal(esperado)
		t.Errorf("%s:\nobtido   %s\nesperado %s", contexto, ob, es)
	}
}
