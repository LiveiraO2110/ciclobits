package usecase

import (
	"errors"
	"net/http"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"
)

var errBanco = errors.New("falha no banco")

// novoCalculo monta o use case sobre os dados informados (mocks em memória).
func novoCalculo(d testutil.DadosCenario) *CalcularNecessidades {
	return NewCalcularNecessidades(
		&mocks.PedidoRepo{ListarFn: func() ([]model.Pedido, error) { return d.Pedidos, nil }},
		&mocks.EstruturaRepo{ListarFn: func() ([]model.EstruturaProduto, error) { return d.Estruturas, nil }},
		&mocks.EstoqueRepo{ListarFn: func() ([]model.Estoque, error) { return d.Estoque, nil }},
		&mocks.OrdemRepo{ListarFn: func(repository.FiltroOrdens) ([]model.OrdemProducao, error) { return d.Ordens, nil }},
	)
}

func calcular(t *testing.T, d testutil.DadosCenario, numeros ...string) entity.NecessidadesEntity {
	t.Helper()
	r, err := novoCalculo(d).Calcular(numeros)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	return r
}

type pedidoEsperado struct {
	numero   string
	qtd      int
	situacao string
	faltas   map[string]float64
}

func exigirPedidos(t *testing.T, obtidos []entity.PedidoNecessidadeEntity, esperados ...pedidoEsperado) {
	t.Helper()
	if len(obtidos) != len(esperados) {
		t.Fatalf("esperava %d pedidos, veio %d: %+v", len(esperados), len(obtidos), obtidos)
	}
	for i, e := range esperados {
		p := obtidos[i]
		if p.Pedido.Numero != e.numero || p.QuantidadeAProduzir != e.qtd || p.Situacao != e.situacao {
			t.Errorf("pedido[%d] = %s qtd %d %s, esperado %s qtd %d %s",
				i, p.Pedido.Numero, p.QuantidadeAProduzir, p.Situacao, e.numero, e.qtd, e.situacao)
		}
		if p.MateriaisEmFalta == nil {
			t.Errorf("%s: MateriaisEmFalta deve ser lista vazia, não nil", p.Pedido.Numero)
		}
		if len(p.MateriaisEmFalta) != len(e.faltas) {
			t.Errorf("%s: faltas = %+v, esperado %v", p.Pedido.Numero, p.MateriaisEmFalta, e.faltas)
			continue
		}
		for _, f := range p.MateriaisEmFalta {
			if e.faltas[f.Material.Codigo] != f.Falta {
				t.Errorf("%s: falta de %s = %v, esperado %v", p.Pedido.Numero, f.Material.Codigo, f.Falta, e.faltas[f.Material.Codigo])
			}
		}
	}
}

type materialEsperado struct {
	codigo                        string
	necessario, saldoLivre, saldo float64
	situacao                      string
}

func exigirMateriais(t *testing.T, obtidos []entity.MaterialNecessarioEntity, esperados ...materialEsperado) {
	t.Helper()
	if obtidos == nil {
		t.Fatal("Materiais deve ser lista vazia, não nil")
	}
	if len(obtidos) != len(esperados) {
		t.Fatalf("esperava %d materiais, veio %d: %+v", len(esperados), len(obtidos), obtidos)
	}
	for i, e := range esperados {
		m := obtidos[i]
		obt := materialEsperado{m.Material.Codigo, m.Necessario, m.SaldoLivre, m.Saldo, m.Situacao}
		if obt != e {
			t.Errorf("material[%d] = %+v, esperado %+v", i, obt, e)
		}
	}
}

func exigirResumo(t *testing.T, r entity.ResumoNecessidadesEntity, esperado entity.ResumoNecessidadesEntity) {
	t.Helper()
	if r != esperado {
		t.Errorf("resumo = %+v, esperado %+v", r, esperado)
	}
}

func TestCalcularTodosOsPedidosAbertos(t *testing.T) {
	// Sem números: PV-001 (pendente) e PV-002 (em produção); PV-003 atendido fica de fora.
	// Simulação isolada: a OP-0003 (para estoque) não consome saldo.
	r := calcular(t, testutil.NovoCenarioPadrao())

	exigirPedidos(t, r.Pedidos,
		pedidoEsperado{"PV-002", 5, entity.SituacaoPedidoAtendivel, nil},                               // entrega 15/11, reserva primeiro
		pedidoEsperado{"PV-001", 5, entity.SituacaoPedidoFaltaMaterial, map[string]float64{"M001": 2}}, // entrega 20/11
	)
	exigirMateriais(t, r.Materiais,
		materialEsperado{"M001", 10, 8, -2, entity.SituacaoFalta},
		materialEsperado{"M002", 22, 28, 6, entity.SituacaoSuficiente},
	)
	exigirResumo(t, r.Resumo, entity.ResumoNecessidadesEntity{ItensCalculados: 2, ItensEmFalta: 1, PedidosAtendiveis: 1, PedidosTotal: 2})

	if r.Pedidos[0].Pedido.Cliente != "Loja B" || r.Pedidos[0].Pedido.Produto.Codigo != "P001" {
		t.Errorf("dados do pedido não preenchidos: %+v", r.Pedidos[0].Pedido)
	}
	if m := r.Materiais[1].Material; m.Descricao != "Tinta" || m.UnidadeMedida != "L" {
		t.Errorf("dados do material não preenchidos: %+v", m)
	}
}

func TestCalcularPedidoInformadoIsolado(t *testing.T) {
	// Só o PV-001 disputa o saldo: os 8 M001 bastam para as 5 unidades.
	r := calcular(t, testutil.NovoCenarioPadrao(), "PV-001")

	exigirPedidos(t, r.Pedidos, pedidoEsperado{"PV-001", 5, entity.SituacaoPedidoAtendivel, nil})
	exigirMateriais(t, r.Materiais,
		materialEsperado{"M001", 5, 8, 3, entity.SituacaoSuficiente},
		materialEsperado{"M002", 11, 28, 17, entity.SituacaoSuficiente},
	)
	exigirResumo(t, r.Resumo, entity.ResumoNecessidadesEntity{ItensCalculados: 2, PedidosAtendiveis: 1, PedidosTotal: 1})
}

func TestCalcularNumerosRepetidosSaoDeduplicados(t *testing.T) {
	r := calcular(t, testutil.NovoCenarioPadrao(), "PV-001", "PV-002", "PV-001")
	exigirPedidos(t, r.Pedidos,
		pedidoEsperado{"PV-002", 5, entity.SituacaoPedidoAtendivel, nil},
		pedidoEsperado{"PV-001", 5, entity.SituacaoPedidoFaltaMaterial, map[string]float64{"M001": 2}},
	)
	if r.Materiais[0].Necessario != 10 {
		t.Fatalf("pedido repetido não pode somar duas vezes: necessário M001 = %v", r.Materiais[0].Necessario)
	}
}

func TestCalcularPedidoEncerradoInformado(t *testing.T) {
	d := testutil.NovoCenarioPadrao()
	d.Pedidos[0].Status = model.PedidoCancelado // PV-001, ainda com 5 a produzir

	r := calcular(t, d, "PV-003", "PV-001")

	exigirPedidos(t, r.Pedidos,
		pedidoEsperado{"PV-003", 0, entity.SituacaoPedidoAtendivel, nil}, // atendido, entrega 10/11
		pedidoEsperado{"PV-001", 0, entity.SituacaoPedidoAtendivel, nil}, // cancelado
	)
	exigirMateriais(t, r.Materiais)
	exigirResumo(t, r.Resumo, entity.ResumoNecessidadesEntity{PedidosAtendiveis: 2, PedidosTotal: 2})
}

func TestCalcularPedidoInexistente(t *testing.T) {
	_, err := novoCalculo(testutil.NovoCenarioPadrao()).Calcular([]string{"PV-001", "PV-999"})
	testutil.ExigirErro(t, err, http.StatusNotFound, "PEDIDO_NAO_ENCONTRADO")
}

func TestCalcularMaterialSemEstoqueEAbaixoDoMinimo(t *testing.T) {
	d := testutil.NovoCenarioPadrao()
	d.Estoque = d.Estoque[:1]      // M002 sem registro de estoque
	d.Estoque[0].EstoqueMinimo = 4 // M001: sobram 3 < 4

	r := calcular(t, d, "PV-001")

	exigirPedidos(t, r.Pedidos, pedidoEsperado{"PV-001", 5, entity.SituacaoPedidoFaltaMaterial, map[string]float64{"M002": 11}})
	exigirMateriais(t, r.Materiais,
		materialEsperado{"M001", 5, 8, 3, entity.SituacaoAbaixoDoMinimo},
		materialEsperado{"M002", 11, 0, -11, entity.SituacaoFalta},
	)
	exigirResumo(t, r.Resumo, entity.ResumoNecessidadesEntity{ItensCalculados: 2, ItensEmFalta: 1, PedidosTotal: 1})
}

func TestCalcularProdutoSemEstrutura(t *testing.T) {
	d := testutil.NovoCenarioPadrao()
	d.Estruturas = nil

	r := calcular(t, d)

	exigirPedidos(t, r.Pedidos,
		pedidoEsperado{"PV-002", 5, entity.SituacaoPedidoAtendivel, nil},
		pedidoEsperado{"PV-001", 5, entity.SituacaoPedidoAtendivel, nil},
	)
	exigirMateriais(t, r.Materiais)
}

func TestCalcularSemPedidosAbertos(t *testing.T) {
	d := testutil.NovoCenarioPadrao()
	d.Pedidos = d.Pedidos[2:] // só o PV-003 (atendido)

	r := calcular(t, d)

	if r.Pedidos == nil || len(r.Pedidos) != 0 {
		t.Fatalf("Pedidos deve ser lista vazia, veio %+v", r.Pedidos)
	}
	exigirMateriais(t, r.Materiais)
	exigirResumo(t, r.Resumo, entity.ResumoNecessidadesEntity{})
}

func TestCalcularErroNosRepositorios(t *testing.T) {
	d := testutil.NovoCenarioPadrao()
	casos := map[string]*CalcularNecessidades{
		"pedidos": NewCalcularNecessidades(&mocks.PedidoRepo{ListarFn: func() ([]model.Pedido, error) { return nil, errBanco }},
			&mocks.EstruturaRepo{}, &mocks.EstoqueRepo{}, &mocks.OrdemRepo{}),
		"estruturas": NewCalcularNecessidades(&mocks.PedidoRepo{ListarFn: func() ([]model.Pedido, error) { return d.Pedidos, nil }},
			&mocks.EstruturaRepo{ListarFn: func() ([]model.EstruturaProduto, error) { return nil, errBanco }}, &mocks.EstoqueRepo{}, &mocks.OrdemRepo{}),
		"estoque": NewCalcularNecessidades(&mocks.PedidoRepo{ListarFn: func() ([]model.Pedido, error) { return d.Pedidos, nil }},
			&mocks.EstruturaRepo{}, &mocks.EstoqueRepo{ListarFn: func() ([]model.Estoque, error) { return nil, errBanco }}, &mocks.OrdemRepo{}),
		"ordens": NewCalcularNecessidades(&mocks.PedidoRepo{ListarFn: func() ([]model.Pedido, error) { return d.Pedidos, nil }},
			&mocks.EstruturaRepo{}, &mocks.EstoqueRepo{},
			&mocks.OrdemRepo{ListarFn: func(repository.FiltroOrdens) ([]model.OrdemProducao, error) { return nil, errBanco }}),
	}
	for nome, uc := range casos {
		if _, err := uc.Calcular(nil); !errors.Is(err, errBanco) {
			t.Errorf("%s: esperava errBanco, veio %v", nome, err)
		}
	}
}
