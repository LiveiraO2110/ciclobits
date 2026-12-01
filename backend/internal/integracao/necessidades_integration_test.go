package integracao

import (
	"fmt"
	"net/http"
	"testing"
)

// Valores esperados derivados do seed com data de referência 2026-11-11.
// Simulação isolada: só os pedidos da requisição disputam o saldo livre do estoque,
// reservando primeiro para a data de entrega mais próxima.

type necessidadesResp struct {
	Resumo struct {
		ItensCalculados   int `json:"itens_calculados"`
		ItensEmFalta      int `json:"itens_em_falta"`
		PedidosAtendiveis int `json:"pedidos_atendiveis"`
		PedidosTotal      int `json:"pedidos_total"`
	} `json:"resumo"`
	Pedidos []struct {
		Numero              string `json:"numero"`
		Cliente             string `json:"cliente"`
		Produto             string `json:"produto"`
		QuantidadeAProduzir int    `json:"quantidade_a_produzir"`
		DataEntrega         string `json:"data_entrega"`
		Situacao            string `json:"situacao"`
		MateriaisEmFalta    []struct {
			Material string  `json:"material"`
			Falta    float64 `json:"falta"`
		} `json:"materiais_em_falta"`
	} `json:"pedidos"`
	Materiais []materialNecessarioResp `json:"materiais"`
}

type materialNecessarioResp struct {
	Codigo        string  `json:"codigo"`
	Descricao     string  `json:"descricao"`
	UnidadeMedida string  `json:"unidade_medida"`
	Necessario    float64 `json:"necessario"`
	SaldoLivre    float64 `json:"saldo_livre"`
	Saldo         float64 `json:"saldo"`
	Situacao      string  `json:"situacao"`
}

var (
	camposPedidoNecessidade   = []string{"numero", "cliente", "produto", "quantidade_a_produzir", "data_entrega", "situacao", "materiais_em_falta"}
	camposMaterialNecessario  = []string{"codigo", "descricao", "unidade_medida", "necessario", "saldo_livre", "saldo", "situacao"}
	camposResumoNecessidades  = []string{"itens_calculados", "itens_em_falta", "pedidos_atendiveis", "pedidos_total"}
	camposRaizNecessidades    = []string{"resumo", "pedidos", "materiais"}
	caminhoCalcularNecessidad = "/necessidades/calcular"
)

type pedidoNecessidadeEsperado struct {
	numero   string
	qtd      int
	entrega  string
	situacao string
	faltas   map[string]float64
}

func (a *ambiente) calcularNecessidades(corpo any) necessidadesResp {
	a.t.Helper()
	r := a.post(caminhoCalcularNecessidad, corpo).exigirStatus(http.StatusOK)

	obj := r.objeto()
	exigirChaves(a.t, "necessidades", obj, camposRaizNecessidades...)
	exigirChaves(a.t, "resumo", obj["resumo"].(map[string]any), camposResumoNecessidades...)
	for i, p := range obj["pedidos"].([]any) {
		exigirChaves(a.t, fmt.Sprintf("pedidos[%d]", i), p.(map[string]any), camposPedidoNecessidade...)
	}
	for i, m := range obj["materiais"].([]any) {
		exigirChaves(a.t, fmt.Sprintf("materiais[%d]", i), m.(map[string]any), camposMaterialNecessario...)
	}

	var n necessidadesResp
	r.decodificar(&n)
	return n
}

func exigirPedidosNecessidade(t *testing.T, n necessidadesResp, esperados ...pedidoNecessidadeEsperado) {
	t.Helper()
	if len(n.Pedidos) != len(esperados) {
		t.Fatalf("esperava %d pedidos, veio %d: %+v", len(esperados), len(n.Pedidos), n.Pedidos)
	}
	for i, e := range esperados {
		p := n.Pedidos[i]
		igual(t, fmt.Sprintf("pedidos[%d].numero", i), p.Numero, e.numero)
		igual(t, p.Numero+" quantidade_a_produzir", p.QuantidadeAProduzir, e.qtd)
		igual(t, p.Numero+" data_entrega", p.DataEntrega, e.entrega)
		igual(t, p.Numero+" situacao", p.Situacao, e.situacao)
		faltas := map[string]float64{}
		for _, f := range p.MateriaisEmFalta {
			faltas[f.Material] = f.Falta
		}
		if e.faltas == nil {
			e.faltas = map[string]float64{}
		}
		igualProfundo(t, p.Numero+" materiais_em_falta", faltas, e.faltas)
	}
}

func TestIntegracaoNecessidades_TodosOsPedidosAbertos(t *testing.T) {
	a := novoAmbiente(t)
	for _, corpo := range []any{map[string]any{}, map[string]any{"pedidos": []string{}}} {
		n := a.calcularNecessidades(corpo)

		// PED-0998 (atendido) e PED-0999 (cancelado) ficam de fora.
		exigirPedidosNecessidade(t, n,
			pedidoNecessidadeEsperado{"PED-1001", 12, "2026-11-20", "atendivel", nil}, // 40 − 28 produzidas
			pedidoNecessidadeEsperado{"PED-1005", 30, "2026-11-25", "atendivel", nil},
			pedidoNecessidadeEsperado{"PED-1002", 8, "2026-11-28", "atendivel", nil}, // 12 − 4 produzidas
			pedidoNecessidadeEsperado{"PED-1003", 15, "2026-12-05", "atendivel", nil},
			pedidoNecessidadeEsperado{"PED-1004", 20, "2026-12-10", "falta_material", map[string]float64{"M007": 6}},
			pedidoNecessidadeEsperado{"PED-1007", 8, "2026-12-12", "falta_material", map[string]float64{"M003": 6}},
			pedidoNecessidadeEsperado{"PED-1006", 60, "2026-12-18", "falta_material", map[string]float64{"M009": 19}},
		)
		igual(t, "PED-1001 cliente", n.Pedidos[0].Cliente, "Pedala Brasil Ltda")
		igual(t, "PED-1001 produto", n.Pedidos[0].Produto, "P001")

		igual(t, "itens_calculados", n.Resumo.ItensCalculados, 30)
		igual(t, "itens_em_falta", n.Resumo.ItensEmFalta, 3)
		igual(t, "pedidos_atendiveis", n.Resumo.PedidosAtendiveis, 4)
		igual(t, "pedidos_total", n.Resumo.PedidosTotal, 7)
		igual(t, "len(materiais)", len(n.Materiais), 30)

		// Ordenados por código; amostra conferida à mão com o seed.
		materiais := map[string]materialNecessarioResp{}
		for i, m := range n.Materiais {
			igual(t, fmt.Sprintf("materiais[%d].codigo", i), m.Codigo, fmt.Sprintf("M%03d", i+1))
			materiais[m.Codigo] = m
		}
		esperados := []materialNecessarioResp{
			{"M001", "Quadro aço aro 26", "UN", 30, 45, 15, "suficiente"},
			{"M002", "Quadro alumínio urbano", "UN", 72, 80, 8, "abaixo_do_minimo"}, // saldo livre 82 − 2 reservado
			{"M003", "Quadro carbono speed", "UN", 16, 10, -6, "falta"},
			{"M007", "Garfo com suspensão MTB", "UN", 20, 14, -6, "falta"},
			{"M009", "Roda aro 26", "UN", 249, 230, -19, "falta"},
			{"M024", "Kit transmissão 1x7", "UN", 117, 125, 8, "abaixo_do_minimo"},
			{"M030", "Tinta epóxi", "L", 39.5, 60, 20.5, "suficiente"}, // perda percentual + 5 reservado
		}
		for _, e := range esperados {
			m := materiais[e.Codigo]
			igual(t, e.Codigo+" descricao", m.Descricao, e.Descricao)
			igual(t, e.Codigo+" unidade_medida", m.UnidadeMedida, e.UnidadeMedida)
			quaseIgual(t, e.Codigo+" necessario", m.Necessario, e.Necessario)
			quaseIgual(t, e.Codigo+" saldo_livre", m.SaldoLivre, e.SaldoLivre)
			quaseIgual(t, e.Codigo+" saldo", m.Saldo, e.Saldo)
			igual(t, e.Codigo+" situacao", m.Situacao, e.Situacao)
		}
	}
}

func TestIntegracaoNecessidades_CorpoVazio(t *testing.T) {
	a := novoAmbiente(t)
	n := a.calcularNecessidades(nil)
	igual(t, "pedidos_total", n.Resumo.PedidosTotal, 7)
}

func TestIntegracaoNecessidades_SimulacaoIsolada(t *testing.T) {
	a := novoAmbiente(t)

	// No planejamento completo o PED-1006 fica sem 19 rodas; sozinho, o saldo livre basta.
	n := a.calcularNecessidades(map[string]any{"pedidos": []string{"PED-1006"}})
	exigirPedidosNecessidade(t, n, pedidoNecessidadeEsperado{"PED-1006", 60, "2026-12-18", "atendivel", nil})
	igual(t, "itens_calculados", n.Resumo.ItensCalculados, 13)
	igual(t, "itens_em_falta", n.Resumo.ItensEmFalta, 0)
	igual(t, "pedidos_atendiveis", n.Resumo.PedidosAtendiveis, 1)
	for _, m := range n.Materiais {
		if m.Codigo == "M009" {
			quaseIgual(t, "M009 necessario", m.Necessario, 120)
			quaseIgual(t, "M009 saldo", m.Saldo, 110)
			igual(t, "M009 situacao", m.Situacao, "suficiente")
		}
	}
}

func TestIntegracaoNecessidades_PedidosInformadosEEncerrados(t *testing.T) {
	a := novoAmbiente(t)

	// Repetidos são ignorados; encerrados entram com 0 a produzir e sem falta.
	n := a.calcularNecessidades(map[string]any{"pedidos": []string{"PED-1007", "PED-0999", "PED-1002", "PED-0998", "PED-1007"}})
	exigirPedidosNecessidade(t, n,
		pedidoNecessidadeEsperado{"PED-0998", 0, "2026-11-03", "atendivel", nil}, // atendido
		pedidoNecessidadeEsperado{"PED-0999", 0, "2026-11-25", "atendivel", nil}, // cancelado
		pedidoNecessidadeEsperado{"PED-1002", 8, "2026-11-28", "atendivel", nil}, // reserva 8 dos 10 quadros
		pedidoNecessidadeEsperado{"PED-1007", 8, "2026-12-12", "falta_material", map[string]float64{"M003": 6}},
	)
	igual(t, "itens_calculados", n.Resumo.ItensCalculados, 11) // só materiais do P003
	igual(t, "itens_em_falta", n.Resumo.ItensEmFalta, 1)
	igual(t, "pedidos_atendiveis", n.Resumo.PedidosAtendiveis, 3)
	igual(t, "pedidos_total", n.Resumo.PedidosTotal, 4)
	igual(t, "materiais[0]", n.Materiais[0], materialNecessarioResp{"M003", "Quadro carbono speed", "UN", 16, 10, -6, "falta"})

	// Só pedidos encerrados: nenhum material calculado.
	n = a.calcularNecessidades(map[string]any{"pedidos": []string{"PED-0998"}})
	igual(t, "len(materiais)", len(n.Materiais), 0)
	igual(t, "pedidos_atendiveis", n.Resumo.PedidosAtendiveis, 1)
}

func TestIntegracaoNecessidades_RespeitaQuantidadeReservada(t *testing.T) {
	a := novoAmbiente(t)
	a.exec("UPDATE estoques SET quantidade_reservada = 4 WHERE material_codigo = 'M003'")

	n := a.calcularNecessidades(map[string]any{"pedidos": []string{"PED-1002"}})
	exigirPedidosNecessidade(t, n, pedidoNecessidadeEsperado{"PED-1002", 8, "2026-11-28", "falta_material", map[string]float64{"M003": 2}})
	igual(t, "materiais[0]", n.Materiais[0], materialNecessarioResp{"M003", "Quadro carbono speed", "UN", 8, 6, -2, "falta"})
}

func TestIntegracaoNecessidades_NaoAlteraDados(t *testing.T) {
	a := novoAmbiente(t)
	type totais struct {
		Disponivel, Reservada float64
		Pedidos               int64
	}
	ler := func() totais {
		var r totais
		a.db.Raw("SELECT SUM(quantidade_disponivel), SUM(quantidade_reservada) FROM estoques").Row().Scan(&r.Disponivel, &r.Reservada)
		a.db.Raw("SELECT COUNT(*) FROM pedidos WHERE status IN ('aceito', 'pendente', 'em_producao')").Row().Scan(&r.Pedidos)
		return r
	}
	antes := ler()
	a.calcularNecessidades(map[string]any{})
	igualProfundo(t, "estoque e pedidos após o cálculo", ler(), antes)
}

func TestIntegracaoNecessidades_Erros(t *testing.T) {
	a := novoAmbiente(t)

	e := a.post(caminhoCalcularNecessidad, map[string]any{"pedidos": []string{"PED-1001", "PED-9999"}}).
		exigirErro(http.StatusNotFound, "PEDIDO_NAO_ENCONTRADO")
	if e.Mensagem != "Pedido PED-9999 não encontrado." {
		t.Errorf("mensagem = %q", e.Mensagem)
	}

	for _, corpo := range []string{`{"pedidos": `, `{"pedidos": "PED-1001"}`, `{"pedidos": [1001]}`} {
		a.post(caminhoCalcularNecessidad, corpo).exigirErro(http.StatusBadRequest, "JSON_INVALIDO")
	}
}
