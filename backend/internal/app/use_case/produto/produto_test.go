package usecase

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"

	"gorm.io/gorm"
)

var errBanco = errors.New("falha no banco")

// --- ListarProdutos --- //

func TestListarProdutos(t *testing.T) {
	var recebido repository.FiltroProdutos
	filtro := repository.FiltroProdutos{Ativo: testutil.Ptr(true), Linha: "L1"}
	repo := &mocks.ProdutoRepo{ListarFn: func(f repository.FiltroProdutos) ([]model.Produto, error) {
		recebido = f
		return []model.Produto{
			testutil.ProdutoP001,
			{Codigo: "P002", Descricao: "Speed", Roteiro: []model.RoteiroEtapa{{Sequencia: 1, RecursoCodigo: "R01", TempoUnitarioMin: 12}}},
		}, nil
	}}

	produtos, err := NewListarProdutos(repo).Listar(filtro)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !reflect.DeepEqual(recebido, filtro) {
		t.Fatalf("filtro repassado = %+v, esperado %+v", recebido, filtro)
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
	produtos, err := NewListarProdutos(&mocks.ProdutoRepo{}).Listar(repository.FiltroProdutos{})
	if err != nil || produtos == nil || len(produtos) != 0 {
		t.Fatalf("esperava lista vazia não nil, veio %v / %v", produtos, err)
	}
}

func TestListarProdutosErroDoRepositorio(t *testing.T) {
	repo := &mocks.ProdutoRepo{ListarFn: func(repository.FiltroProdutos) ([]model.Produto, error) { return nil, errBanco }}
	if _, err := NewListarProdutos(repo).Listar(repository.FiltroProdutos{}); !errors.Is(err, errBanco) {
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

func TestBuscarProdutoErros(t *testing.T) {
	casos := []struct {
		nome   string
		codigo string
		repoFn func(string) (model.Produto, error)
		status int    // 0 = erro genérico (vira 500 no controller)
		cod    string // código do schema Erro
	}{
		{"código vazio", "", nil, http.StatusBadRequest, "CODIGO_OBRIGATORIO"},
		{"não encontrado", "P999", func(string) (model.Produto, error) { return model.Produto{}, gorm.ErrRecordNotFound }, http.StatusNotFound, "PRODUTO_NAO_ENCONTRADO"},
		{"erro do banco", "P001", func(string) (model.Produto, error) { return model.Produto{}, errBanco }, 0, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			chamou := false
			repo := &mocks.ProdutoRepo{BuscarPorCodigoFn: func(codigo string) (model.Produto, error) {
				chamou = true
				return c.repoFn(codigo)
			}}
			p, err := NewBuscarPorCodigo(repo).Buscar(c.codigo)
			if c.status != 0 {
				testutil.ExigirErro(t, err, c.status, c.cod)
			} else if !errors.Is(err, errBanco) {
				t.Fatalf("esperava o erro do repositório, veio %v", err)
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

type estruturaMocks struct {
	produto   *mocks.ProdutoRepo
	estrutura *mocks.EstruturaRepo
	estoque   *mocks.EstoqueRepo
}

// novaObtencaoEstrutura monta o use case com o cenário padrão: P001 usa M001 e M002;
// P002 também usa M002 e P003 também usa M002 — M001 é exclusivo do P001.
func novaObtencaoEstrutura() (*ObterEstruturaProduto, *estruturaMocks) {
	d := testutil.NovoCenarioPadrao()
	p001 := estruturaP001()
	outros := []model.EstruturaProduto{
		p001,
		{ProdutoCodigo: "P003", Componentes: []model.Componente{{MaterialCodigo: "M002"}}},
		{ProdutoCodigo: "P002", Componentes: []model.Componente{{MaterialCodigo: "M002"}, {MaterialCodigo: "M009"}}},
	}
	m := &estruturaMocks{
		produto: &mocks.ProdutoRepo{BuscarPorCodigoFn: func(string) (model.Produto, error) { return testutil.ProdutoP001, nil }},
		estrutura: &mocks.EstruturaRepo{
			BuscarEstruturaPorCodigoFn: func(string) (model.EstruturaProduto, error) { return p001, nil },
			ListarFn:                   func() ([]model.EstruturaProduto, error) { return outros, nil },
		},
		estoque: &mocks.EstoqueRepo{BuscarPorMateriaisFn: func([]string) ([]model.Estoque, error) { return d.Estoque, nil }},
	}
	return NewObterEstruturaProduto(m.produto, m.estrutura, m.estoque), m
}

func TestObterEstruturaProduto(t *testing.T) {
	uc, m := novaObtencaoEstrutura()
	var codigos []string
	m.estoque.BuscarPorMateriaisFn = func(c []string) ([]model.Estoque, error) {
		codigos = c
		return testutil.NovoCenarioPadrao().Estoque, nil
	}

	e, err := uc.ObterEstrturaProduto("P001")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if e.Produto.Codigo != "P001" || e.Produto.Descricao != "Bicicleta Urbana" || len(e.Componentes) != 2 {
		t.Fatalf("estrutura mal mapeada: %+v", e)
	}
	if !reflect.DeepEqual(codigos, []string{"M001", "M002"}) {
		t.Fatalf("materiais pedidos ao estoque = %v", codigos)
	}
	m001, m002 := e.Componentes[0], e.Componentes[1]
	if m002.Material.Codigo != "M002" || *m002.PerdaPercentual != 10 {
		t.Fatalf("componente mal mapeado: %+v", m002)
	}
	// Saldo livre = disponível − reservado: M001 8, M002 30 − 2 = 28.
	if m001.SaldoLivre != 8 || m002.SaldoLivre != 28 {
		t.Fatalf("saldo livre = %v / %v", m001.SaldoLivre, m002.SaldoLivre)
	}
	// M001 é exclusivo (lista vazia, não nil); M002 também é usado por P002 e P003, em ordem.
	if m001.TambemUsadoEm == nil || len(m001.TambemUsadoEm) != 0 {
		t.Fatalf("M001 tambem_usado_em = %#v", m001.TambemUsadoEm)
	}
	if !reflect.DeepEqual(m002.TambemUsadoEm, []string{"P002", "P003"}) {
		t.Fatalf("M002 tambem_usado_em = %v", m002.TambemUsadoEm)
	}
}

func TestObterEstruturaProdutoSemEstoque(t *testing.T) {
	uc, m := novaObtencaoEstrutura()
	m.estoque.BuscarPorMateriaisFn = nil // nenhum registro de estoque → saldo 0
	e, err := uc.ObterEstrturaProduto("P001")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	for _, c := range e.Componentes {
		if c.SaldoLivre != 0 {
			t.Fatalf("%s sem estoque deveria ter saldo 0, veio %v", c.Material.Codigo, c.SaldoLivre)
		}
	}
}

func TestObterEstruturaProdutoSemEstrutura(t *testing.T) {
	uc, m := novaObtencaoEstrutura()
	m.estrutura.BuscarEstruturaPorCodigoFn = func(string) (model.EstruturaProduto, error) {
		return model.EstruturaProduto{}, gorm.ErrRecordNotFound
	}
	e, err := uc.ObterEstrturaProduto("P001")
	if err != nil {
		t.Fatalf("produto sem estrutura deveria responder vazio, veio erro %v", err)
	}
	if e.Produto.Codigo != "P001" || len(e.Componentes) != 0 {
		t.Fatalf("estrutura = %+v", e)
	}
}

func TestObterEstruturaProdutoErros(t *testing.T) {
	casos := []struct {
		nome    string
		codigo  string
		ajustar func(m *estruturaMocks)
		status  int // 0 = erro genérico do repositório
		cod     string
	}{
		{"código vazio", "", func(m *estruturaMocks) {
			m.produto.BuscarPorCodigoFn = func(string) (model.Produto, error) {
				t.Fatal("código vazio não deveria consultar o repositório")
				return model.Produto{}, nil
			}
		}, http.StatusBadRequest, "CODIGO_OBRIGATORIO"},
		{"produto não encontrado", "P999", func(m *estruturaMocks) {
			m.produto.BuscarPorCodigoFn = func(string) (model.Produto, error) { return model.Produto{}, gorm.ErrRecordNotFound }
		}, http.StatusNotFound, "PRODUTO_NAO_ENCONTRADO"},
		{"erro ao buscar produto", "P001", func(m *estruturaMocks) {
			m.produto.BuscarPorCodigoFn = func(string) (model.Produto, error) { return model.Produto{}, errBanco }
		}, 0, ""},
		{"erro ao buscar estrutura", "P001", func(m *estruturaMocks) {
			m.estrutura.BuscarEstruturaPorCodigoFn = func(string) (model.EstruturaProduto, error) { return model.EstruturaProduto{}, errBanco }
		}, 0, ""},
		{"erro ao buscar estoque", "P001", func(m *estruturaMocks) {
			m.estoque.BuscarPorMateriaisFn = func([]string) ([]model.Estoque, error) { return nil, errBanco }
		}, 0, ""},
		{"erro ao listar estruturas", "P001", func(m *estruturaMocks) {
			m.estrutura.ListarFn = func() ([]model.EstruturaProduto, error) { return nil, errBanco }
		}, 0, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			uc, m := novaObtencaoEstrutura()
			c.ajustar(m)
			_, err := uc.ObterEstrturaProduto(c.codigo)
			if c.status != 0 {
				testutil.ExigirErro(t, err, c.status, c.cod)
			} else if !errors.Is(err, errBanco) {
				t.Fatalf("esperava o erro do repositório, veio %v", err)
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
