package usecase

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"

	"gorm.io/gorm"
)

var errBanco = errors.New("falha no banco")

// --- ListarProdutos --- //

func TestListarProdutos(t *testing.T) {
	repo := &mocks.ProdutoRepo{ListarFn: func() ([]model.Produto, error) {
		return []model.Produto{
			testutil.ProdutoP001,
			{Codigo: "P002", Descricao: "Speed", Roteiro: []model.RoteiroEtapa{{Sequencia: 1, RecursoCodigo: "R01", TempoUnitarioMin: 12}}},
		}, nil
	}}

	produtos, err := NewListarProdutos(repo).Listar()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(produtos) != 2 || produtos[0].Codigo != "P001" || produtos[1].Codigo != "P002" {
		t.Fatalf("produtos mal mapeados: %+v", produtos)
	}
	if produtos[0].LinhaProducao == nil || produtos[0].LinhaProducao.Codigo != "L1" {
		t.Fatalf("linha do produto perdida: %+v", produtos[0].LinhaProducao)
	}
	if len(produtos[1].Roteiro) != 1 || produtos[1].Roteiro[0].Recurso.Codigo != "R01" {
		t.Fatalf("roteiro perdido: %+v", produtos[1].Roteiro)
	}
}

func TestListarProdutosVazioRetornaListaVazia(t *testing.T) {
	produtos, err := NewListarProdutos(&mocks.ProdutoRepo{}).Listar()
	if err != nil || produtos == nil || len(produtos) != 0 {
		t.Fatalf("esperava lista vazia não nil, veio %v / %v", produtos, err)
	}
}

func TestListarProdutosErroDoRepositorio(t *testing.T) {
	repo := &mocks.ProdutoRepo{ListarFn: func() ([]model.Produto, error) { return nil, errBanco }}
	if _, err := NewListarProdutos(repo).Listar(); !errors.Is(err, errBanco) {
		t.Fatalf("esperava o erro do repositório, veio %v", err)
	}
}

// --- BuscarPorCodigo --- //

func TestBuscarProdutoPorCodigo(t *testing.T) {
	var recebido string
	repo := &mocks.ProdutoRepo{BuscarPorCodigoFn: func(codigo string) (model.Produto, error) {
		recebido = codigo
		return testutil.ProdutoP001, nil
	}}
	p, err := NewBuscarPorCodigo(repo).Buscar("P001")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if recebido != "P001" || p.Codigo != "P001" || p.Descricao != "Bicicleta Urbana" || !p.Ativo {
		t.Fatalf("produto mal mapeado: %+v", p)
	}
}

// Os erros abaixo NÃO seguem o schema Erro (são errors.New genéricos e viram 500 no
// controller, em vez de 404 como pede o openapi). Os testes documentam o comportamento atual.
func TestBuscarProdutoErros(t *testing.T) {
	casos := []struct {
		nome   string
		codigo string
		repoFn func(string) (model.Produto, error)
	}{
		{"código vazio", "", nil},
		{"não encontrado", "P999", func(string) (model.Produto, error) { return model.Produto{}, gorm.ErrRecordNotFound }},
		{"erro do banco", "P001", func(string) (model.Produto, error) { return model.Produto{}, errBanco }},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			chamou := false
			repo := &mocks.ProdutoRepo{BuscarPorCodigoFn: func(codigo string) (model.Produto, error) {
				chamou = true
				return c.repoFn(codigo)
			}}
			p, err := NewBuscarPorCodigo(repo).Buscar(c.codigo)
			if err == nil {
				t.Fatal("esperava erro")
			}
			if !reflect.DeepEqual(p, entity.ProdutoEntity{}) {
				t.Fatalf("produto deveria vir zerado, veio %+v", p)
			}
			if c.repoFn == nil && chamou {
				t.Fatal("código vazio não deveria consultar o repositório")
			}
		})
	}
}

// --- ObterEstruturaProduto --- //

func estruturaP001() model.EstruturaProduto {
	return testutil.NovoCenarioPadrao().Estruturas[0]
}

func TestObterEstruturaProduto(t *testing.T) {
	repo := &mocks.EstruturaRepo{BuscarEstruturaPorCodigoFn: func(codigo string) (model.EstruturaProduto, error) {
		if codigo != "P001" {
			t.Fatalf("código repassado errado: %s", codigo)
		}
		e := estruturaP001()
		e.Produto = testutil.ProdutoP001
		return e, nil
	}}
	e, err := NewObterEstruturaProduto(repo).ObterEstrturaProduto("P001")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if e.Produto.Codigo != "P001" || len(e.Componentes) != 2 || e.Componentes[1].Material.Codigo != "M002" || *e.Componentes[1].PerdaPercentual != 10 {
		t.Fatalf("estrutura mal mapeada: %+v", e)
	}
}

// Assim como em BuscarPorCodigo, os erros são genéricos (o openapi pede 404 com schema Erro).
func TestObterEstruturaProdutoErros(t *testing.T) {
	casos := []struct {
		nome   string
		codigo string
		err    error
	}{
		{"código vazio", "", nil},
		{"não encontrada", "P999", gorm.ErrRecordNotFound},
		{"erro do banco", "P001", errBanco},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			repo := &mocks.EstruturaRepo{BuscarEstruturaPorCodigoFn: func(string) (model.EstruturaProduto, error) {
				if c.err == nil {
					t.Fatal("código vazio não deveria consultar o repositório")
				}
				return model.EstruturaProduto{}, c.err
			}}
			if _, err := NewObterEstruturaProduto(repo).ObterEstrturaProduto(c.codigo); err == nil {
				t.Fatal("esperava erro")
			}
		})
	}
}

// --- SimularProducao --- //

type simuladorMocks struct {
	produto   *mocks.ProdutoRepo
	estrutura *mocks.EstruturaRepo
	estoque   *mocks.EstoqueRepo
	codigos   []string // materiais pedidos ao estoque
}

func novoSimulador() (*SimularProducao, *simuladorMocks) {
	d := testutil.NovoCenarioPadrao()
	estrutura := d.Estruturas[0]
	// M003 não tem estoque: deve aparecer com saldo 0.
	estrutura.Componentes = append(estrutura.Componentes, model.Componente{
		MaterialCodigo: "M003", Material: model.Material{Codigo: "M003", Descricao: "Selim", UnidadeMedida: "UN"}, Quantidade: 1,
	})
	m := &simuladorMocks{}
	m.produto = &mocks.ProdutoRepo{BuscarPorCodigoFn: func(string) (model.Produto, error) { return testutil.ProdutoP001, nil }}
	m.estrutura = &mocks.EstruturaRepo{BuscarEstruturaPorCodigoFn: func(string) (model.EstruturaProduto, error) { return estrutura, nil }}
	m.estoque = &mocks.EstoqueRepo{BuscarPorMateriaisFn: func(codigos []string) ([]model.Estoque, error) {
		m.codigos = codigos
		return d.Estoque, nil
	}}
	return NewSimularProducao(m.produto, m.estrutura, m.estoque), m
}

func TestSimularProducao(t *testing.T) {
	s, m := novoSimulador()

	sim, err := s.Simular("P001", 5)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !reflect.DeepEqual(m.codigos, []string{"M001", "M002", "M003"}) {
		t.Fatalf("materiais consultados = %v", m.codigos)
	}
	if sim.Produto.Codigo != "P001" || sim.Quantidade != 5 || sim.AbaixoLoteMinimo {
		t.Fatalf("cabeçalho da simulação errado: %+v", sim)
	}
	if sim.SemFaltas {
		t.Fatal("M003 sem estoque deveria gerar falta")
	}

	esperado := map[string]struct {
		necessario, saldo float64
		situacao          string
	}{
		"M001": {5, 8, entity.SituacaoSuficiente},   // sobra 3 ≥ mínimo 2
		"M002": {11, 28, entity.SituacaoSuficiente}, // 5 × 2 × 1,1; sobra 17 ≥ 5
		"M003": {5, 0, entity.SituacaoFalta},
	}
	if len(sim.Componentes) != 3 {
		t.Fatalf("esperava 3 componentes, veio %d", len(sim.Componentes))
	}
	for _, c := range sim.Componentes {
		e := esperado[c.Material.Codigo]
		if c.Necessario != e.necessario || c.SaldoLivre != e.saldo || c.Situacao != e.situacao {
			t.Errorf("%s: necessário %v saldo %v situação %s; esperado %+v", c.Material.Codigo, c.Necessario, c.SaldoLivre, c.Situacao, e)
		}
	}
	if sim.Componentes[1].QuantidadePorUnidade != 2 || *sim.Componentes[1].PerdaPercentual != 10 {
		t.Fatalf("dados do componente perdidos: %+v", sim.Componentes[1])
	}
}

func TestSimularProducaoAbaixoDoMinimoEAbaixoDoLote(t *testing.T) {
	s, m := novoSimulador()
	// Sem M003, para isolar as outras situações.
	m.estrutura.BuscarEstruturaPorCodigoFn = func(string) (model.EstruturaProduto, error) { return estruturaP001(), nil }

	sim, err := s.Simular("P001", 7) // M001: precisa 7, saldo 8, sobra 1 < mínimo 2
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if sim.Componentes[0].Situacao != entity.SituacaoAbaixoDoMinimo {
		t.Fatalf("M001 deveria estar abaixo do mínimo: %+v", sim.Componentes[0])
	}
	if !sim.SemFaltas {
		t.Fatal("abaixo do mínimo não é falta")
	}

	sim, _ = s.Simular("P001", 1) // lote mínimo do P001 é 2
	if !sim.AbaixoLoteMinimo {
		t.Fatal("quantidade 1 deveria estar abaixo do lote mínimo")
	}
}

func TestSimularProducaoSemEstrutura(t *testing.T) {
	s, m := novoSimulador()
	m.estrutura.BuscarEstruturaPorCodigoFn = func(string) (model.EstruturaProduto, error) {
		return model.EstruturaProduto{}, gorm.ErrRecordNotFound
	}
	sim, err := s.Simular("P001", 3)
	if err != nil {
		t.Fatalf("produto sem estrutura não é erro: %v", err)
	}
	if !sim.SemFaltas || sim.Componentes == nil || len(sim.Componentes) != 0 {
		t.Fatalf("esperava simulação sem componentes e sem faltas: %+v", sim)
	}
	if len(m.codigos) != 0 {
		t.Fatalf("não deveria pedir materiais ao estoque: %v", m.codigos)
	}
}

func TestSimularProducaoQuantidadeInvalida(t *testing.T) {
	for _, q := range []int{0, -1} {
		s, _ := novoSimulador()
		_, err := s.Simular("P001", q)
		e := testutil.ExigirErro(t, err, http.StatusBadRequest, "QUANTIDADE_INVALIDA")
		testutil.ExigirCampoNoDetalhe(t, e, "quantidade")
	}
}

func TestSimularProducaoProdutoNaoEncontrado(t *testing.T) {
	s, m := novoSimulador()
	m.produto.BuscarPorCodigoFn = func(string) (model.Produto, error) { return model.Produto{}, gorm.ErrRecordNotFound }
	_, err := s.Simular("P999", 1)
	testutil.ExigirErro(t, err, http.StatusNotFound, "PRODUTO_NAO_ENCONTRADO")
}

func TestSimularProducaoErrosDosRepositorios(t *testing.T) {
	casos := map[string]func(*simuladorMocks){
		"produto": func(m *simuladorMocks) {
			m.produto.BuscarPorCodigoFn = func(string) (model.Produto, error) { return model.Produto{}, errBanco }
		},
		"estrutura": func(m *simuladorMocks) {
			m.estrutura.BuscarEstruturaPorCodigoFn = func(string) (model.EstruturaProduto, error) { return model.EstruturaProduto{}, errBanco }
		},
		"estoque": func(m *simuladorMocks) {
			m.estoque.BuscarPorMateriaisFn = func([]string) ([]model.Estoque, error) { return nil, errBanco }
		},
	}
	for nome, quebrar := range casos {
		t.Run(nome, func(t *testing.T) {
			s, m := novoSimulador()
			quebrar(m)
			if _, err := s.Simular("P001", 1); !errors.Is(err, errBanco) {
				t.Fatalf("esperava o erro do repositório, veio %v", err)
			}
		})
	}
}
