package usecase

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/testutil"
)

// --- ListarOrdens --- //

func TestListarOrdensRepassaFiltroEMantemOrdemDoRepositorio(t *testing.T) {
	a := novoAmbiente()
	filtro := repository.FiltroOrdens{Linha: "L1", Status: []string{model.OrdemProducaoEmProducao, model.OrdemProducaoPlanejada}}

	ordens, err := a.listar().Listar(filtro)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(a.ordemRepo.Filtros) != 1 || !reflect.DeepEqual(a.ordemRepo.Filtros[0], filtro) {
		t.Fatalf("filtro repassado = %+v", a.ordemRepo.Filtros)
	}
	if len(ordens) != 2 || ordens[0].Numero != "OP-0001" || ordens[1].Numero != "OP-0002" {
		t.Fatalf("ordens = %+v", ordens)
	}
	// Campos calculados vêm do cenário.
	if !ordens[0].Atrasada || ordens[1].DiasDeFolga == nil || *ordens[1].DiasDeFolga != -2 || ordens[1].AvisoMaterial == nil {
		t.Fatalf("campos calculados ausentes: %+v / %+v", ordens[0], ordens[1])
	}
}

func TestListarOrdensSemResultadoRetornaListaVazia(t *testing.T) {
	a := novoAmbiente()
	ordens, err := a.listar().Listar(repository.FiltroOrdens{Pedido: "PV-999"})
	if err != nil || ordens == nil || len(ordens) != 0 {
		t.Fatalf("esperava lista vazia não nil, veio %v / %v", ordens, err)
	}
}

func TestListarOrdensIgnoraOrdemForaDoCenario(t *testing.T) {
	a := novoAmbiente()
	a.ordemRepo.ListarFn = func(repository.FiltroOrdens) ([]model.OrdemProducao, error) {
		return []model.OrdemProducao{{Numero: "OP-0003"}, {Numero: "OP-FANTASMA"}}, nil
	}
	ordens, err := a.listar().Listar(repository.FiltroOrdens{})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(ordens) != 1 || ordens[0].Numero != "OP-0003" {
		t.Fatalf("ordens = %+v", ordens)
	}
}

func TestListarOrdensStatusInvalido(t *testing.T) {
	a := novoAmbiente()
	_, err := a.listar().Listar(repository.FiltroOrdens{Status: []string{model.OrdemProducaoLiberada, "atrasada"}})
	e := testutil.ExigirErro(t, err, http.StatusBadRequest, "STATUS_INVALIDO")
	testutil.ExigirCampoNoDetalhe(t, e, "status")
	if len(a.ordemRepo.Filtros) != 0 {
		t.Fatal("não deveria consultar o repositório com status inválido")
	}
}

func TestListarOrdensErros(t *testing.T) {
	t.Run("repositório", func(t *testing.T) {
		a := novoAmbiente()
		a.ordemRepo.ListarFn = func(repository.FiltroOrdens) ([]model.OrdemProducao, error) { return nil, errBanco }
		if _, err := a.listar().Listar(repository.FiltroOrdens{}); !errors.Is(err, errBanco) {
			t.Fatalf("esperava o erro do repositório, veio %v", err)
		}
	})
	t.Run("cenário", func(t *testing.T) {
		a := novoAmbiente()
		a.cenarioErr = errBanco
		if _, err := a.listar().Listar(repository.FiltroOrdens{}); !errors.Is(err, errBanco) {
			t.Fatalf("esperava o erro do cenário, veio %v", err)
		}
	})
}

// --- ObterOrdem --- //

func TestObterOrdem(t *testing.T) {
	a := novoAmbiente()
	o, err := a.obter().Obter("OP-0003")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if o.Numero != "OP-0003" || o.LinhaProducao.Codigo != "L2" || o.Pedido != nil || o.DiasDeFolga != nil {
		t.Fatalf("ordem errada: %+v", o)
	}
	if o.AvisoMaterial == nil || *o.AvisoMaterial != "Falta material - Quadro alumínio (4 un), Tinta (2.8 l)" {
		t.Fatalf("aviso de material = %v", o.AvisoMaterial)
	}
}

func TestObterOrdemNaoEncontrada(t *testing.T) {
	a := novoAmbiente()
	_, err := a.obter().Obter("OP-9999")
	testutil.ExigirErro(t, err, http.StatusNotFound, "ORDEM_NAO_ENCONTRADA")
}

func TestObterOrdemAusenteNoCenario(t *testing.T) {
	// Existe no repositório, mas some do cenário recarregado (ex.: removida em paralelo).
	a := novoAmbiente()
	a.ordemRepo.BuscarPorNumeroFn = func(string) (model.OrdemProducao, error) { return model.OrdemProducao{Numero: "OP-0100"}, nil }
	_, err := a.obter().Obter("OP-0100")
	testutil.ExigirErro(t, err, http.StatusNotFound, "ORDEM_NAO_ENCONTRADA")
}

func TestObterOrdemErros(t *testing.T) {
	t.Run("repositório", func(t *testing.T) {
		a := novoAmbiente()
		a.ordemRepo.BuscarPorNumeroFn = func(string) (model.OrdemProducao, error) { return model.OrdemProducao{}, errBanco }
		if _, err := a.obter().Obter("OP-0001"); !errors.Is(err, errBanco) {
			t.Fatalf("esperava o erro do repositório, veio %v", err)
		}
	})
	t.Run("cenário", func(t *testing.T) {
		a := novoAmbiente()
		a.cenarioErr = errBanco
		if _, err := a.obter().Obter("OP-0001"); !errors.Is(err, errBanco) {
			t.Fatalf("esperava o erro do cenário, veio %v", err)
		}
	})
}

// --- ListarApontamentos --- //

func TestListarApontamentos(t *testing.T) {
	a := novoAmbiente()
	a.apontamentos = []model.Apontamento{
		{ID: 1, OrdemProducaoNumero: "OP-0001", Data: testutil.Data("2026-11-04"), QuantidadeProduzida: 2},
		{ID: 2, OrdemProducaoNumero: "OP-0002", Data: testutil.Data("2026-11-05"), QuantidadeProduzida: 9},
		{ID: 3, OrdemProducaoNumero: "OP-0001", Data: testutil.Data("2026-11-06"), QuantidadeProduzida: 1, QuantidadeRefugada: 1},
	}
	aps, err := a.listarApontamentos().Listar("OP-0001")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(aps) != 2 || aps[0].ID != 1 || aps[1].ID != 3 || aps[1].QuantidadeRefugada != 1 || aps[1].OrdemProducaoNumero != "OP-0001" {
		t.Fatalf("apontamentos = %+v", aps)
	}
}

func TestListarApontamentosVazio(t *testing.T) {
	a := novoAmbiente()
	aps, err := a.listarApontamentos().Listar("OP-0002")
	if err != nil || aps == nil || len(aps) != 0 {
		t.Fatalf("esperava lista vazia não nil, veio %v / %v", aps, err)
	}
}

func TestListarApontamentosOrdemNaoEncontrada(t *testing.T) {
	a := novoAmbiente()
	_, err := a.listarApontamentos().Listar("OP-9999")
	testutil.ExigirErro(t, err, http.StatusNotFound, "ORDEM_NAO_ENCONTRADA")
}

func TestListarApontamentosErros(t *testing.T) {
	t.Run("ordem", func(t *testing.T) {
		a := novoAmbiente()
		a.ordemRepo.BuscarPorNumeroFn = func(string) (model.OrdemProducao, error) { return model.OrdemProducao{}, errBanco }
		if _, err := a.listarApontamentos().Listar("OP-0001"); !errors.Is(err, errBanco) {
			t.Fatalf("esperava o erro do repositório, veio %v", err)
		}
	})
	t.Run("apontamentos", func(t *testing.T) {
		a := novoAmbiente()
		a.apontamentoRepo.ListarPorOrdemFn = func(string) ([]model.Apontamento, error) { return nil, errBanco }
		if _, err := a.listarApontamentos().Listar("OP-0001"); !errors.Is(err, errBanco) {
			t.Fatalf("esperava o erro do repositório, veio %v", err)
		}
	})
}
