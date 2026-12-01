package integracao

import (
	"fmt"
	"net/http"
	"testing"
)

// Valores esperados derivados do seed com data de referência 2026-11-11.
// Faltas após a reserva por prazo: PED-1004 (M007), PED-1007 (M003) e PED-1006 (M009).

type resumoOrdemResp struct {
	Numero   string `json:"numero"`
	Status   string `json:"status"`
	Atrasada bool   `json:"atrasada"`
}

type pedidoResp struct {
	Numero              string            `json:"numero"`
	Cliente             string            `json:"cliente"`
	Produto             string            `json:"produto"`
	ProdutoDescricao    string            `json:"produto_descricao"`
	Quantidade          int               `json:"quantidade"`
	DataPedido          string            `json:"data_pedido"`
	DataEntrega         string            `json:"data_entrega"`
	Prioridade          string            `json:"prioridade"`
	Status              string            `json:"status"`
	QuantidadeProduzida int               `json:"quantidade_produzida"`
	QuantidadeAProduzir int               `json:"quantidade_a_produzir"`
	DiasParaEntrega     int               `json:"dias_para_entrega"`
	Materiais           *string           `json:"materiais"`
	Ordens              []resumoOrdemResp `json:"ordens"`
}

var camposPedido = []string{
	"numero", "cliente", "produto", "produto_descricao", "quantidade", "data_pedido", "data_entrega",
	"prioridade", "status", "quantidade_produzida", "quantidade_a_produzir", "dias_para_entrega", "materiais", "ordens",
}

// camposPedidoEncerrado: atendidos/cancelados não têm `materiais`.
var camposPedidoEncerrado = []string{
	"numero", "cliente", "produto", "produto_descricao", "quantidade", "data_pedido", "data_entrega",
	"prioridade", "status", "quantidade_produzida", "quantidade_a_produzir", "dias_para_entrega", "ordens",
}

func numerosPedidos(ps []pedidoResp) []string {
	n := make([]string, 0, len(ps))
	for _, p := range ps {
		n = append(n, p.Numero)
	}
	return n
}

func TestIntegracaoPedidos_ListarTodosComCamposCalculados(t *testing.T) {
	a := novoAmbiente(t)
	r := a.get("/pedidos").exigirStatus(http.StatusOK)

	var pedidos []pedidoResp
	r.decodificar(&pedidos)
	// Ordenados por data_entrega (empate PED-0999/PED-1005 em 25/11 desfeito pelo número).
	igualSlice(t, "ordem da lista", numerosPedidos(pedidos), []string{
		"PED-0998", "PED-1001", "PED-0999", "PED-1005", "PED-1002", "PED-1003", "PED-1004", "PED-1007", "PED-1006",
	})

	for i, obj := range r.lista() {
		contexto := fmt.Sprintf("pedido[%d] %v", i, obj["numero"])
		if s := obj["status"]; s == "atendido" || s == "cancelado" {
			exigirChaves(t, contexto, obj, camposPedidoEncerrado...)
		} else {
			exigirChaves(t, contexto, obj, camposPedido...)
		}
	}

	type esperado struct {
		produzida, aProduzir, dias int
		materiais                  *string
		ordens                     []resumoOrdemResp
	}
	atendivel, falta := ptr("atendivel"), ptr("falta_material")
	esperados := map[string]esperado{
		"PED-0998": {6, 0, -8, nil, []resumoOrdemResp{{"OP-0007", "concluida", false}}},
		"PED-0999": {0, 10, 14, nil, []resumoOrdemResp{{"OP-0009", "cancelada", false}}},
		"PED-1001": {28, 12, 9, atendivel, []resumoOrdemResp{{"OP-0001", "em_producao", false}}},
		"PED-1002": {4, 8, 17, atendivel, []resumoOrdemResp{{"OP-0004", "em_producao", true}}},
		"PED-1003": {0, 15, 24, atendivel, []resumoOrdemResp{{"OP-0006", "planejada", false}}},
		"PED-1004": {0, 20, 29, falta, []resumoOrdemResp{{"OP-0005", "planejada", false}}},
		"PED-1005": {0, 30, 14, atendivel, []resumoOrdemResp{{"OP-0002", "liberada", false}}},
		"PED-1006": {0, 60, 37, falta, []resumoOrdemResp{{"OP-0003", "planejada", false}}},
		"PED-1007": {0, 8, 31, falta, []resumoOrdemResp{}},
	}
	for _, p := range pedidos {
		e := esperados[p.Numero]
		igual(t, p.Numero+" quantidade_produzida", p.QuantidadeProduzida, e.produzida)
		igual(t, p.Numero+" quantidade_a_produzir", p.QuantidadeAProduzir, e.aProduzir)
		igual(t, p.Numero+" dias_para_entrega", p.DiasParaEntrega, e.dias)
		ptrIgual(t, p.Numero+" materiais", p.Materiais, e.materiais)
		igualProfundo(t, p.Numero+" ordens", p.Ordens, e.ordens)
	}
}

func TestIntegracaoPedidos_DadosPersistidos(t *testing.T) {
	a := novoAmbiente(t)
	var p pedidoResp
	a.get("/pedidos/PED-1001").exigirStatus(http.StatusOK).decodificar(&p)
	igualProfundo(t, "PED-1001", p, pedidoResp{
		Numero: "PED-1001", Cliente: "Pedala Brasil Ltda", Produto: "P001", ProdutoDescricao: p.ProdutoDescricao,
		Quantidade: 40, DataPedido: "2026-10-20", DataEntrega: "2026-11-20", Prioridade: "alta", Status: "em_producao",
		QuantidadeProduzida: 28, QuantidadeAProduzir: 12, DiasParaEntrega: 9, Materiais: ptr("atendivel"),
		Ordens: []resumoOrdemResp{{"OP-0001", "em_producao", false}},
	})
	if p.ProdutoDescricao == "" {
		t.Error("produto_descricao vazio")
	}
}

func TestIntegracaoPedidos_FiltroStatus(t *testing.T) {
	a := novoAmbiente(t)
	casos := map[string][]string{
		"/pedidos?status=em_producao":                 {"PED-1001", "PED-1002"},
		"/pedidos?status=atendido,cancelado":          {"PED-0998", "PED-0999"},
		"/pedidos?status=pendente&status=em_producao": {"PED-1001", "PED-1005", "PED-1002", "PED-1003", "PED-1004", "PED-1006"},
		"/pedidos?status=aceito":                      {"PED-1007"},
		"/pedidos?status=":                            {"PED-0998", "PED-1001", "PED-0999", "PED-1005", "PED-1002", "PED-1003", "PED-1004", "PED-1007", "PED-1006"},
	}
	for url, esperado := range casos {
		var ps []pedidoResp
		a.get(url).exigirStatus(http.StatusOK).decodificar(&ps)
		igualSlice(t, url, numerosPedidos(ps), esperado)
	}

	e := a.get("/pedidos?status=pendente,entregue").exigirErro(http.StatusBadRequest, "STATUS_INVALIDO")
	igualSlice(t, "campos do erro", e.campos(), []string{"status"})
}

func TestIntegracaoPedidos_FiltroAtendivel(t *testing.T) {
	a := novoAmbiente(t)
	casos := map[string][]string{
		// PED-1007 (único aceito no seed) falta M003.
		"/pedidos?status=aceito&atendivel=true":  {},
		"/pedidos?status=aceito&atendivel=false": {"PED-1007"},
		// Encerrados (atendido/cancelado) nunca entram no filtro de atendível.
		"/pedidos?status=atendido,cancelado&atendivel=true": {},
	}
	for url, esperado := range casos {
		var ps []pedidoResp
		a.get(url).exigirStatus(http.StatusOK).decodificar(&ps)
		igualSlice(t, url, numerosPedidos(ps), esperado)
	}

	var todos, atendiveis []pedidoResp
	a.get("/pedidos").exigirStatus(http.StatusOK).decodificar(&todos)
	a.get("/pedidos?atendivel=true").exigirStatus(http.StatusOK).decodificar(&atendiveis)
	var esperado []string
	for _, p := range todos {
		if p.Materiais != nil && *p.Materiais == "atendivel" {
			esperado = append(esperado, p.Numero)
		}
	}
	igualSlice(t, "atendivel=true", numerosPedidos(atendiveis), esperado)

	// Pedido novo (aceito) com material disponível aparece no filtro do modal de ordens.
	var novo pedidoResp
	a.post("/pedidos", corpoPedido()).exigirStatus(http.StatusCreated).decodificar(&novo)
	var ps []pedidoResp
	a.get("/pedidos?status=aceito&atendivel=true").exigirStatus(http.StatusOK).decodificar(&ps)
	igualSlice(t, "aceitos atendíveis após criar", numerosPedidos(ps), []string{novo.Numero})

	a.get("/pedidos?atendivel=talvez").exigirErro(http.StatusBadRequest, "ATENDIVEL_INVALIDO")
}

func TestIntegracaoPedidos_ObterNaoEncontrado(t *testing.T) {
	a := novoAmbiente(t)
	a.get("/pedidos/PED-9999").exigirErro(http.StatusNotFound, "PEDIDO_NAO_ENCONTRADO")
}

func corpoPedido() map[string]any {
	return map[string]any{
		"cliente": "Bicicletaria Central", "produto": "P005", "quantidade": 2,
		"data_pedido": "2026-11-11", "data_entrega": "2026-11-12", "prioridade": "normal",
	}
}

func TestIntegracaoPedidos_Criar(t *testing.T) {
	a := novoAmbiente(t)

	r := a.post("/pedidos", corpoPedido()).exigirStatus(http.StatusCreated)
	exigirChaves(t, "criado", r.objeto(), camposPedido...)
	var p pedidoResp
	r.decodificar(&p)
	igual(t, "numero gerado", p.Numero, "PED-1008")
	igual(t, "status padrão", p.Status, "aceito")
	igual(t, "quantidade_produzida", p.QuantidadeProduzida, 0)
	igual(t, "quantidade_a_produzir", p.QuantidadeAProduzir, 2)
	igual(t, "dias_para_entrega", p.DiasParaEntrega, 1)
	ptrIgual(t, "materiais", p.Materiais, ptr("atendivel"))
	igualProfundo(t, "ordens", p.Ordens, []resumoOrdemResp{})

	// Persistido: aparece no GET e na lista, na posição do prazo (primeiro em aberto).
	var obtido pedidoResp
	a.get("/pedidos/PED-1008").exigirStatus(http.StatusOK).decodificar(&obtido)
	igualProfundo(t, "GET após criar", obtido, p)
	var ps []pedidoResp
	a.get("/pedidos?status=aceito").exigirStatus(http.StatusOK).decodificar(&ps)
	igual(t, "primeiro aceito", ps[0].Numero, "PED-1008")

	// O próximo número continua a sequência; número informado é respeitado.
	var p2 pedidoResp
	a.post("/pedidos", corpoPedido()).exigirStatus(http.StatusCreated).decodificar(&p2)
	igual(t, "segundo número gerado", p2.Numero, "PED-1009")
	corpo := corpoPedido()
	corpo["numero"] = "PED-5000"
	corpo["status"] = "aceito"
	var p3 pedidoResp
	a.post("/pedidos", corpo).exigirStatus(http.StatusCreated).decodificar(&p3)
	igual(t, "número informado", p3.Numero, "PED-5000")

	// O pedido novo já pode receber ordens de produção.
	a.post("/ordens-producao", map[string]any{
		"produto": "P005", "pedido": "PED-1008", "quantidade_planejada": 5, "linha": "L1", "prioridade": "normal",
		"data_inicio_prevista": "2026-11-11", "data_fim_prevista": "2026-11-12",
	}).exigirStatus(http.StatusCreated)
	a.get("/pedidos/PED-1008").exigirStatus(http.StatusOK).decodificar(&obtido)
	igual(t, "ordens após criar OP", len(obtido.Ordens), 1)
	igual(t, "status após criar OP", obtido.Status, "pendente")
}

func TestIntegracaoPedidos_CriarComFaltaDeMaterial(t *testing.T) {
	a := novoAmbiente(t)
	corpo := corpoPedido()
	corpo["produto"], corpo["quantidade"], corpo["data_entrega"] = "P004", 10, "2026-12-31" // depois do PED-1004, que já falta M007
	var p pedidoResp
	a.post("/pedidos", corpo).exigirStatus(http.StatusCreated).decodificar(&p)
	ptrIgual(t, "materiais", p.Materiais, ptr("falta_material"))
}

func TestIntegracaoPedidos_CriarErros(t *testing.T) {
	a := novoAmbiente(t)
	a.exec("UPDATE produtos SET ativo = false WHERE codigo = 'P004'")

	casos := []struct {
		nome    string
		ajustar func(map[string]any)
		status  int
		codigo  string
		campos  []string
	}{
		{"campos ausentes", func(c map[string]any) {
			for k := range c {
				delete(c, k)
			}
		}, 400, "CAMPOS_INVALIDOS", []string{"cliente", "data_entrega", "data_pedido", "prioridade", "produto", "quantidade"}},
		{"tipo errado", func(c map[string]any) { c["quantidade"] = "dois" }, 400, "CAMPOS_INVALIDOS", []string{"quantidade"}},
		{"data inválida", func(c map[string]any) { c["data_entrega"] = "2026-13-01" }, 400, "CAMPOS_INVALIDOS", []string{"data_entrega"}},
		{"cliente vazio", func(c map[string]any) { c["cliente"] = " " }, 400, "CAMPOS_INVALIDOS", []string{"cliente"}},
		{"quantidade zero", func(c map[string]any) { c["quantidade"] = 0 }, 400, "QUANTIDADE_INVALIDA", []string{"quantidade"}},
		{"quantidade acima de int16", func(c map[string]any) { c["quantidade"] = 40000 }, 400, "QUANTIDADE_INVALIDA", []string{"quantidade"}},
		{"prioridade fora do domínio", func(c map[string]any) { c["prioridade"] = "media" }, 400, "PRIORIDADE_INVALIDA", []string{"prioridade"}},
		{"status fora do domínio", func(c map[string]any) { c["status"] = "entregue" }, 400, "STATUS_INVALIDO", []string{"status"}},
		{"número duplicado", func(c map[string]any) { c["numero"] = "PED-1001" }, 409, "NUMERO_DUPLICADO", nil},
		{"status inicial diferente de pendente", func(c map[string]any) { c["status"] = "em_producao" }, 422, "PEDIDO_STATUS_INICIAL_INVALIDO", []string{"status"}},
		{"produto inexistente", func(c map[string]any) { c["produto"] = "P999" }, 422, "PRODUTO_INEXISTENTE", []string{"produto"}},
		{"produto inativo", func(c map[string]any) { c["produto"] = "P004" }, 422, "PRODUTO_INATIVO", []string{"produto"}},
		{"entrega antes do pedido", func(c map[string]any) { c["data_entrega"] = "2026-11-10" }, 422, "DATAS_INVALIDAS", []string{"data_entrega"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			corpo := corpoPedido()
			c.ajustar(corpo)
			e := a.post("/pedidos", corpo).exigirErro(c.status, c.codigo)
			if c.campos != nil {
				igualSlice(t, "campos do erro", e.campos(), c.campos)
			}
		})
	}

	a.post("/pedidos", `{"cliente": `).exigirErro(http.StatusBadRequest, "JSON_INVALIDO")

	// Nada foi gravado.
	var ps []pedidoResp
	a.get("/pedidos").exigirStatus(http.StatusOK).decodificar(&ps)
	igual(t, "total de pedidos", len(ps), 9)
}
