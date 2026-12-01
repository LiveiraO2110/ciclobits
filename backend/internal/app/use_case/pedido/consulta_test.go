package usecase

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/testutil"
)

func numerosPedidos(ps []entity.PedidoDetalheEntity) []string {
	r := make([]string, 0, len(ps))
	for _, p := range ps {
		r = append(r, p.Numero)
	}
	return r
}

func TestListarPedidosOrdenadosPorEntrega(t *testing.T) {
	ps, err := novoAmbiente().listar().Listar(nil, nil)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	// Entregas: PV-003 10/11, PV-002 15/11, PV-001 20/11.
	if got := numerosPedidos(ps); !reflect.DeepEqual(got, []string{"PV-003", "PV-002", "PV-001"}) {
		t.Fatalf("ordem = %v", got)
	}
}

func TestListarPedidosDesempataPorNumero(t *testing.T) {
	a := novoAmbiente()
	a.dados.Pedidos[0].DataEntrega = a.dados.Pedidos[1].DataEntrega // PV-001 e PV-002 em 15/11
	ps, err := a.listar().Listar(nil, nil)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if got := numerosPedidos(ps); !reflect.DeepEqual(got, []string{"PV-003", "PV-001", "PV-002"}) {
		t.Fatalf("ordem = %v", got)
	}
}

func TestListarPedidosCamposCalculados(t *testing.T) {
	ps, err := novoAmbiente().listar().Listar(nil, nil)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	porNumero := map[string]entity.PedidoDetalheEntity{}
	for _, p := range ps {
		porNumero[p.Numero] = p
	}

	esperados := map[string]struct {
		produzida, aProduzir, dias int
		materiais                  *string
		ordens                     []entity.ResumoOrdemEntity
	}{
		"PV-001": {0, 5, 9, testutil.Ptr(entity.MateriaisFaltaMaterial),
			[]entity.ResumoOrdemEntity{{Numero: "OP-0002", Status: "planejada", Atrasada: false}}},
		"PV-002": {3, 5, 4, testutil.Ptr(entity.MateriaisAtendivel),
			[]entity.ResumoOrdemEntity{{Numero: "OP-0001", Status: "em_producao", Atrasada: true}}},
		"PV-003": {100, 0, -1, nil,
			[]entity.ResumoOrdemEntity{{Numero: "OP-0004", Status: "concluida", Atrasada: false}}},
	}
	for numero, e := range esperados {
		p := porNumero[numero]
		if p.QuantidadeProduzida != e.produzida || p.QuantidadeAProduzir != e.aProduzir || p.DiasParaEntrega != e.dias {
			t.Errorf("%s: produzida %d, a produzir %d, dias %d; esperado %d, %d, %d",
				numero, p.QuantidadeProduzida, p.QuantidadeAProduzir, p.DiasParaEntrega, e.produzida, e.aProduzir, e.dias)
		}
		if !reflect.DeepEqual(p.Materiais, e.materiais) {
			t.Errorf("%s: materiais = %v, esperado %v", numero, deref(p.Materiais), deref(e.materiais))
		}
		if !reflect.DeepEqual(p.Ordens, e.ordens) {
			t.Errorf("%s: ordens = %+v, esperado %+v", numero, p.Ordens, e.ordens)
		}
	}
	// Dados persistidos e produto vêm junto.
	if p := porNumero["PV-002"]; p.Cliente != "Loja B" || p.Produto.Codigo != "P001" || p.Produto.Descricao != "Bicicleta Urbana" || p.Status != "em_producao" {
		t.Fatalf("PV-002 = %+v", p)
	}
}

func TestListarPedidosSemOrdensTemListaVazia(t *testing.T) {
	a := novoAmbiente()
	a.dados.Ordens = nil
	ps, err := a.listar().Listar(nil, nil)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	for _, p := range ps {
		if p.Ordens == nil || len(p.Ordens) != 0 {
			t.Fatalf("%s: ordens deveria ser lista vazia, veio %#v", p.Numero, p.Ordens)
		}
	}
}

func TestListarPedidosQuantidadeAProduzirNuncaNegativa(t *testing.T) {
	a := novoAmbiente()
	a.dados.Ordens[3].QuantidadeProduzida = 120 // PV-003: 100 pedidas, 120 produzidas
	ps, _ := a.listar().Listar(nil, nil)
	for _, p := range ps {
		if p.Numero == "PV-003" && (p.QuantidadeAProduzir != 0 || p.QuantidadeProduzida != 120) {
			t.Fatalf("PV-003: produzida %d, a produzir %d", p.QuantidadeProduzida, p.QuantidadeAProduzir)
		}
	}
}

func TestListarPedidosPedidoCanceladoSemMateriais(t *testing.T) {
	a := novoAmbiente()
	a.dados.Pedidos[0].Status = "cancelado" // PV-001
	ps, _ := a.listar().Listar(nil, nil)
	for _, p := range ps {
		if p.Numero == "PV-001" && p.Materiais != nil {
			t.Fatalf("pedido cancelado não deveria ter materiais: %v", *p.Materiais)
		}
	}
}

func TestListarPedidosFiltroStatus(t *testing.T) {
	casos := []struct {
		status   []string
		esperado []string
	}{
		{[]string{"pendente"}, []string{"PV-001"}},
		{[]string{"pendente", "em_producao"}, []string{"PV-002", "PV-001"}},
		{[]string{"atendido", "atendido"}, []string{"PV-003"}},
		{[]string{"cancelado"}, []string{}},
		{[]string{}, []string{"PV-003", "PV-002", "PV-001"}},
	}
	for _, c := range casos {
		ps, err := novoAmbiente().listar().Listar(c.status, nil)
		if err != nil {
			t.Fatalf("%v: erro inesperado: %v", c.status, err)
		}
		if got := numerosPedidos(ps); !reflect.DeepEqual(got, c.esperado) {
			t.Errorf("%v: %v, esperado %v", c.status, got, c.esperado)
		}
	}
}

func TestListarPedidosFiltroAtendivel(t *testing.T) {
	// PV-002 atendível; PV-001 com falta de material; PV-003 atendido (sem situação de materiais).
	verdadeiro, falso := true, false
	casos := []struct {
		status    []string
		atendivel *bool
		esperado  []string
	}{
		{nil, &verdadeiro, []string{"PV-002"}},
		{nil, &falso, []string{"PV-001"}},
		{[]string{"pendente"}, &verdadeiro, []string{}},
		{[]string{"em_producao"}, &verdadeiro, []string{"PV-002"}},
	}
	for _, c := range casos {
		ps, err := novoAmbiente().listar().Listar(c.status, c.atendivel)
		if err != nil {
			t.Fatalf("%v/%v: erro inesperado: %v", c.status, *c.atendivel, err)
		}
		if got := numerosPedidos(ps); !reflect.DeepEqual(got, c.esperado) {
			t.Errorf("%v/%v: %v, esperado %v", c.status, *c.atendivel, got, c.esperado)
		}
	}
}

func TestListarPedidosStatusInvalido(t *testing.T) {
	a := novoAmbiente()
	a.cenarioErr = errors.New("não deveria carregar")
	_, err := a.listar().Listar([]string{"pendente", "entregue"}, nil)
	e := testutil.ExigirErro(t, err, http.StatusBadRequest, "STATUS_INVALIDO")
	testutil.ExigirCampoNoDetalhe(t, e, "status")
}

func TestListarPedidosErroDoCenario(t *testing.T) {
	a := novoAmbiente()
	a.cenarioErr = errBanco
	if _, err := a.listar().Listar(nil, nil); !errors.Is(err, errBanco) {
		t.Fatalf("esperava errBanco, veio %v", err)
	}
}

func TestObterPedido(t *testing.T) {
	p, err := novoAmbiente().obter().Obter("PV-002")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if p.Numero != "PV-002" || p.QuantidadeProduzida != 3 || p.QuantidadeAProduzir != 5 || p.DiasParaEntrega != 4 ||
		p.Materiais == nil || *p.Materiais != entity.MateriaisAtendivel || len(p.Ordens) != 1 {
		t.Fatalf("pedido = %+v", p)
	}
}

func TestObterPedidoNaoEncontrado(t *testing.T) {
	_, err := novoAmbiente().obter().Obter("PV-999")
	testutil.ExigirErro(t, err, http.StatusNotFound, "PEDIDO_NAO_ENCONTRADO")
}

func TestObterPedidoErroDoCenario(t *testing.T) {
	a := novoAmbiente()
	a.cenarioErr = errBanco
	if _, err := a.obter().Obter("PV-001"); !errors.Is(err, errBanco) {
		t.Fatalf("esperava errBanco, veio %v", err)
	}
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}
