package usecase

import (
	"errors"
	"math"
	"net/http"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/testutil"
)

func TestRegistrarApontamentoParcial(t *testing.T) {
	a := novoAmbiente()
	dia := testutil.Data("2026-11-18")

	o, err := a.registrar().Registrar("OP-0002", NovoApontamento{Data: dia, QuantidadeProduzida: 2, QuantidadeRefugada: 1})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	ap := a.apontamentoRepo.Registrado
	if ap == nil || ap.OrdemProducaoNumero != "OP-0002" || !ap.Data.Equal(dia) || ap.QuantidadeProduzida != 2 || ap.QuantidadeRefugada != 1 {
		t.Fatalf("apontamento gravado errado: %+v", ap)
	}
	// Primeira produção leva a ordem para em_producao; só a própria ordem é gravada.
	if len(a.apontamentoRepo.OrdensGravadas) != 1 {
		t.Fatalf("esperava gravar só a ordem apontada, veio %d", len(a.apontamentoRepo.OrdensGravadas))
	}
	g := a.apontamentoRepo.OrdensGravadas[0]
	if g.Status != model.OrdemProducaoEmProducao || g.QuantidadeProduzida != 2 || g.QuantidadeRefugada != 1 || g.DataConclusao != nil {
		t.Fatalf("ordem gravada errada: %+v", g)
	}
	if len(a.consultasLinha) != 0 {
		t.Fatal("ordem não concluída não deveria reordenar a linha")
	}
	if o.Status != model.OrdemProducaoEmProducao || o.QuantidadeProduzida != 2 {
		t.Fatalf("ordem retornada errada: %+v", o)
	}
}

func TestRegistrarApontamentoAvancaPedido(t *testing.T) {
	casos := []struct{ antes, depois string }{
		{model.PedidoAceito, model.PedidoEmProducao},
		{model.PedidoPendente, model.PedidoEmProducao},
		{model.PedidoEmProducao, model.PedidoEmProducao},
		{model.PedidoCancelado, model.PedidoCancelado},
	}
	for _, c := range casos {
		a := novoAmbiente()
		p := a.pedidos["PV-001"] // OP-0002 é do PV-001
		p.Status = c.antes
		a.pedidos["PV-001"] = p
		if _, err := a.registrar().Registrar("OP-0002", NovoApontamento{Data: testutil.Data("2026-11-18"), QuantidadeProduzida: 1}); err != nil {
			t.Fatalf("%s: erro inesperado: %v", c.antes, err)
		}
		if got := a.pedidos["PV-001"].Status; got != c.depois {
			t.Errorf("%s: pedido ficou %s, esperado %s", c.antes, got, c.depois)
		}
	}
}

func TestRegistrarApontamentoConcluiOrdem(t *testing.T) {
	a := novoAmbiente()
	dia := testutil.Data("2026-11-12")

	// OP-0001: 3 de 8 produzidas; o apontamento de 5 completa a ordem.
	o, err := a.registrar().Registrar("OP-0001", NovoApontamento{Data: dia, QuantidadeProduzida: 5})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	g := a.ordens["OP-0001"]
	if g.Status != model.OrdemProducaoConcluida || g.QuantidadeProduzida != 8 {
		t.Fatalf("ordem deveria estar concluída: %+v", g)
	}
	if g.DataConclusao == nil || !g.DataConclusao.Equal(dia) {
		t.Fatalf("data_conclusao deveria ser a data do apontamento, veio %v", g.DataConclusao)
	}
	// Sai da fila da L1: OP-0002 passa a ser a primeira, na mesma transação.
	if len(a.apontamentoRepo.OrdensGravadas) != 2 || a.apontamentoRepo.OrdensGravadas[1].Numero != "OP-0002" || a.apontamentoRepo.OrdensGravadas[1].SequenciaProgramacao != 1 {
		t.Fatalf("ordens gravadas = %+v", a.apontamentoRepo.OrdensGravadas)
	}
	if o.Atrasada || o.AvisoMaterial != nil {
		t.Fatalf("ordem concluída não fica atrasada nem com aviso: %+v", o)
	}
}

func TestRegistrarApontamentoValidacoes(t *testing.T) {
	dia := testutil.Data("2026-11-12")
	casos := []struct {
		nome    string
		numero  string
		novo    NovoApontamento
		ajustar func(*ambiente)
		status  int
		codigo  string
		campo   string
	}{
		{"ordem inexistente", "OP-9999", NovoApontamento{Data: dia, QuantidadeProduzida: 1}, nil, http.StatusNotFound, "ORDEM_NAO_ENCONTRADA", ""},
		{"produzida zero", "OP-0002", NovoApontamento{Data: dia}, nil, http.StatusBadRequest, "QUANTIDADE_INVALIDA", "quantidade_produzida"},
		{"refugada negativa", "OP-0002", NovoApontamento{Data: dia, QuantidadeProduzida: 1, QuantidadeRefugada: -1}, nil, http.StatusBadRequest, "QUANTIDADE_INVALIDA", "quantidade_refugada"},
		{"ordem concluída", "OP-0004", NovoApontamento{Data: dia, QuantidadeProduzida: 1}, nil, http.StatusUnprocessableEntity, "ORDEM_ENCERRADA", ""},
		{"ordem cancelada", "OP-0002", NovoApontamento{Data: dia, QuantidadeProduzida: 1}, func(a *ambiente) {
			o := a.ordens["OP-0002"]
			o.Status = model.OrdemProducaoCancelada
			a.ordens["OP-0002"] = o
		}, http.StatusUnprocessableEntity, "ORDEM_ENCERRADA", ""},
		{"excede o restante", "OP-0001", NovoApontamento{Data: dia, QuantidadeProduzida: 6}, nil, http.StatusUnprocessableEntity, "QUANTIDADE_EXCEDE_RESTANTE", "quantidade_produzida"},
		{"refugo acumulado estoura int16", "OP-0002", NovoApontamento{Data: dia, QuantidadeProduzida: 1, QuantidadeRefugada: 1000}, func(a *ambiente) {
			o := a.ordens["OP-0002"]
			o.QuantidadeRefugada = math.MaxInt16 - 10
			a.ordens["OP-0002"] = o
		}, http.StatusBadRequest, "QUANTIDADE_INVALIDA", "quantidade_refugada"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAmbiente()
			if c.ajustar != nil {
				c.ajustar(a)
			}
			_, err := a.registrar().Registrar(c.numero, c.novo)
			e := testutil.ExigirErro(t, err, c.status, c.codigo)
			if c.campo != "" {
				testutil.ExigirCampoNoDetalhe(t, e, c.campo)
			}
			if a.apontamentoRepo.Registrado != nil {
				t.Fatal("não deveria gravar o apontamento")
			}
		})
	}
}

func TestRegistrarApontamentoErrosDosRepositorios(t *testing.T) {
	casos := map[string]struct {
		numero  string
		qtd     int
		quebrar func(*ambiente)
	}{
		"buscar ordem": {"OP-0002", 1, func(a *ambiente) {
			a.ordemRepo.BuscarPorNumeroFn = func(string) (model.OrdemProducao, error) { return model.OrdemProducao{}, errBanco }
		}},
		"abertas da linha (ao concluir)": {"OP-0001", 5, func(a *ambiente) {
			a.ordemRepo.ListarAbertasDaLinhaFn = func(string) ([]model.OrdemProducao, error) { return nil, errBanco }
		}},
		"gravar": {"OP-0002", 1, func(a *ambiente) {
			a.apontamentoRepo.RegistrarComOrdensFn = func(model.Apontamento, ...model.OrdemProducao) error { return errBanco }
		}},
		"cenário": {"OP-0002", 1, func(a *ambiente) { a.cenarioErr = errBanco }},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			a := novoAmbiente()
			c.quebrar(a)
			_, err := a.registrar().Registrar(c.numero, NovoApontamento{Data: testutil.Referencia, QuantidadeProduzida: c.qtd})
			if !errors.Is(err, errBanco) {
				t.Fatalf("esperava o erro do repositório, veio %v", err)
			}
		})
	}
}
