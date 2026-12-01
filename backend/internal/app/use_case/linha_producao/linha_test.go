package usecase

import (
	"errors"
	"net/http"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"

	"gorm.io/gorm"
)

var errBanco = errors.New("falha no banco")

type linhaMocks struct {
	linhas   *mocks.LinhaRepo
	recursos *mocks.RecursoRepo
	cenario  *mocks.Cenario
	pedidas  []string // linhas cujos recursos foram consultados
}

func novosMocks() *linhaMocks {
	d := testutil.NovoCenarioPadrao()
	m := &linhaMocks{
		linhas: &mocks.LinhaRepo{
			ListarFn: func() ([]model.LinhaProducao, error) {
				return []model.LinhaProducao{testutil.LinhaL1, testutil.LinhaL2}, nil
			},
			BuscarPorCodigoFn: func(codigo string) (model.LinhaProducao, error) {
				switch codigo {
				case "L1":
					return testutil.LinhaL1, nil
				case "L2":
					return testutil.LinhaL2, nil
				}
				return model.LinhaProducao{}, gorm.ErrRecordNotFound
			},
		},
		cenario: &mocks.Cenario{Cenario: regras.MontarCenario(testutil.Referencia, d.Pedidos, d.Ordens, d.Estruturas, d.Estoque)},
	}
	m.recursos = &mocks.RecursoRepo{ListarPorLinhaFn: func(linha string) ([]model.Recurso, error) {
		m.pedidas = append(m.pedidas, linha)
		if linha == "L1" {
			return []model.Recurso{
				{Codigo: "R01", Descricao: "Corte", LinhaCodigo: testutil.Ptr("L1")},
				{Codigo: "R02", Descricao: "Solda", LinhaCodigo: testutil.Ptr("L1")},
			}, nil
		}
		return nil, nil
	}}
	return m
}

func TestListarLinhas(t *testing.T) {
	m := novosMocks()
	linhas, err := NewListarLinhas(m.linhas, m.recursos, m.cenario).Listar()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(linhas) != 2 {
		t.Fatalf("esperava 2 linhas, veio %d", len(linhas))
	}
	if m.cenario.Chamadas != 1 {
		t.Fatalf("o cenário deve ser carregado uma única vez, foi %d", m.cenario.Chamadas)
	}

	l1 := linhas[0]
	if l1.Linha.Codigo != "L1" || l1.Linha.Nome != "Linha Urbana" || l1.Linha.CapacidadeUnDia != 10 {
		t.Fatalf("dados da L1 errados: %+v", l1.Linha)
	}
	if len(l1.Etapas) != 2 || l1.Etapas[0].Recurso.Codigo != "R01" || l1.Etapas[1].Sequencia != 2 {
		t.Fatalf("etapas da L1 erradas: %+v", l1.Etapas)
	}
	if l1.OrdensAtivas != 2 || l1.UnidadesRestantes != 10 || l1.CargaDias != 1 || len(l1.Ordens) != 3 {
		t.Fatalf("carga da L1 errada: %+v", l1)
	}
	// As ordens vêm do cenário, já com os campos calculados.
	if !l1.Ordens[0].Atrasada {
		t.Fatal("OP-0001 deveria vir marcada como atrasada")
	}

	l2 := linhas[1]
	if len(l2.Etapas) != 0 || l2.OrdensAtivas != 1 || l2.UnidadesRestantes != 4 || l2.CargaDias != 1 {
		t.Fatalf("carga da L2 errada: %+v", l2)
	}
}

func TestListarLinhasVazio(t *testing.T) {
	m := novosMocks()
	m.linhas.ListarFn = func() ([]model.LinhaProducao, error) { return nil, nil }
	linhas, err := NewListarLinhas(m.linhas, m.recursos, m.cenario).Listar()
	if err != nil || linhas == nil || len(linhas) != 0 {
		t.Fatalf("esperava lista vazia não nil, veio %v / %v", linhas, err)
	}
}

func TestListarLinhasErros(t *testing.T) {
	casos := map[string]func(*linhaMocks){
		"linhas": func(m *linhaMocks) {
			m.linhas.ListarFn = func() ([]model.LinhaProducao, error) { return nil, errBanco }
		},
		"cenário": func(m *linhaMocks) { m.cenario.Err = errBanco },
		"recursos": func(m *linhaMocks) {
			m.recursos.ListarPorLinhaFn = func(string) ([]model.Recurso, error) { return nil, errBanco }
		},
	}
	for nome, quebrar := range casos {
		t.Run(nome, func(t *testing.T) {
			m := novosMocks()
			quebrar(m)
			if _, err := NewListarLinhas(m.linhas, m.recursos, m.cenario).Listar(); !errors.Is(err, errBanco) {
				t.Fatalf("esperava o erro do repositório, veio %v", err)
			}
		})
	}
}

func TestObterLinha(t *testing.T) {
	m := novosMocks()
	linha, err := NewObterLinha(m.linhas, m.recursos, m.cenario).Obter("L1")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if linha.Linha.Codigo != "L1" || len(linha.Etapas) != 2 || linha.OrdensAtivas != 2 {
		t.Fatalf("linha errada: %+v", linha)
	}
	if len(m.pedidas) != 1 || m.pedidas[0] != "L1" {
		t.Fatalf("recursos consultados = %v, esperado só L1", m.pedidas)
	}
}

func TestObterLinhaNaoEncontrada(t *testing.T) {
	m := novosMocks()
	_, err := NewObterLinha(m.linhas, m.recursos, m.cenario).Obter("L9")
	testutil.ExigirErro(t, err, http.StatusNotFound, "LINHA_NAO_ENCONTRADA")
	if m.cenario.Chamadas != 0 {
		t.Fatal("não deveria carregar o cenário para linha inexistente")
	}
}

func TestObterLinhaErros(t *testing.T) {
	casos := map[string]func(*linhaMocks){
		"linha": func(m *linhaMocks) {
			m.linhas.BuscarPorCodigoFn = func(string) (model.LinhaProducao, error) { return model.LinhaProducao{}, errBanco }
		},
		"cenário": func(m *linhaMocks) { m.cenario.Err = errBanco },
		"recursos": func(m *linhaMocks) {
			m.recursos.ListarPorLinhaFn = func(string) ([]model.Recurso, error) { return nil, errBanco }
		},
	}
	for nome, quebrar := range casos {
		t.Run(nome, func(t *testing.T) {
			m := novosMocks()
			quebrar(m)
			if _, err := NewObterLinha(m.linhas, m.recursos, m.cenario).Obter("L1"); !errors.Is(err, errBanco) {
				t.Fatalf("esperava o erro do repositório, veio %v", err)
			}
		})
	}
}
