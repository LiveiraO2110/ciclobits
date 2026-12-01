package controller

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	usecase "ciclobits/internal/app/use_case/pedido"
	"ciclobits/internal/testutil"
)

func pedidoExemplo() entity.PedidoDetalheEntity {
	return entity.PedidoDetalheEntity{
		PedidoEntity: entity.PedidoEntity{
			Numero: "PED-1001", Cliente: "Pedala Brasil", Produto: entity.ProdutoEntity{Codigo: "P001", Descricao: "Bicicleta Urbana"},
			Quantidade: 40, DataPedido: testutil.Data("2026-10-20"), DataEntrega: testutil.Data("2026-11-20"),
			Prioridade: "alta", Status: "em_producao",
		},
		QuantidadeProduzida: 28,
		QuantidadeAProduzir: 12,
		DiasParaEntrega:     9,
		Materiais:           testutil.Ptr("atendivel"),
		Ordens:              []entity.ResumoOrdemEntity{{Numero: "OP-0001", Status: "em_producao", Atrasada: true}},
	}
}

var chavesPedido = []string{
	"numero", "cliente", "produto", "produto_descricao", "quantidade", "data_pedido", "data_entrega", "prioridade",
	"status", "quantidade_produzida", "quantidade_a_produzir", "dias_para_entrega", "materiais", "ordens",
}

// mockPedidos implementa os use cases de pedido usados pelo controller.
type mockPedidos struct {
	pedidos []entity.PedidoDetalheEntity
	pedido  entity.PedidoDetalheEntity
	err     error

	chamado   bool
	status    []string
	atendivel *bool
	numero    string
	novo      usecase.NovoPedido
}

type (
	pedidosListadorMock struct{ *mockPedidos }
	pedidoCriadorMock   struct{ *mockPedidos }
	pedidoObtentorMock  struct{ *mockPedidos }
)

func (m pedidosListadorMock) Listar(status []string, atendivel *bool) ([]entity.PedidoDetalheEntity, error) {
	m.chamado, m.status, m.atendivel = true, status, atendivel
	return m.pedidos, m.err
}

func (m pedidoCriadorMock) Criar(n usecase.NovoPedido) (entity.PedidoDetalheEntity, error) {
	m.chamado, m.novo = true, n
	return m.pedido, m.err
}

func (m pedidoObtentorMock) Obter(numero string) (entity.PedidoDetalheEntity, error) {
	m.chamado, m.numero = true, numero
	return m.pedido, m.err
}

func novoControllerPedidos(m *mockPedidos) *PedidoController {
	return NewPedidoController(pedidosListadorMock{m}, pedidoCriadorMock{m}, pedidoObtentorMock{m})
}

// --- Listar --- //

func TestPedidosListar(t *testing.T) {
	encerrado := pedidoExemplo()
	encerrado.Numero, encerrado.Status, encerrado.Materiais, encerrado.Ordens = "PED-0998", "atendido", nil, []entity.ResumoOrdemEntity{}
	m := &mockPedidos{pedidos: []entity.PedidoDetalheEntity{pedidoExemplo(), encerrado}}

	w := executar(t, http.MethodGet, "/pedidos", "/pedidos", "", novoControllerPedidos(m).Listar)
	exigirStatus(t, w, http.StatusOK)
	l := lista(t, w)
	if len(l) != 2 {
		t.Fatalf("esperava 2 pedidos, veio %d", len(l))
	}

	p := l[0]
	exigirChaves(t, p, chavesPedido...)
	esperado := map[string]any{
		"numero": "PED-1001", "cliente": "Pedala Brasil", "produto": "P001", "produto_descricao": "Bicicleta Urbana",
		"quantidade": 40.0, "data_pedido": "2026-10-20", "data_entrega": "2026-11-20", "prioridade": "alta",
		"status": "em_producao", "quantidade_produzida": 28.0, "quantidade_a_produzir": 12.0, "dias_para_entrega": 9.0,
		"materiais": "atendivel",
	}
	for k, v := range esperado {
		if p[k] != v {
			t.Errorf("%s = %v, esperado %v", k, p[k], v)
		}
	}
	ordens := []any{map[string]any{"numero": "OP-0001", "status": "em_producao", "atrasada": true}}
	if !reflect.DeepEqual(p["ordens"], ordens) {
		t.Errorf("ordens = %v", p["ordens"])
	}

	// Pedido encerrado: sem "materiais" e com ordens [].
	semMateriais := []string{}
	for _, k := range chavesPedido {
		if k != "materiais" {
			semMateriais = append(semMateriais, k)
		}
	}
	exigirChaves(t, l[1], semMateriais...)
	if o, ok := l[1]["ordens"].([]any); !ok || len(o) != 0 {
		t.Errorf("ordens do encerrado = %#v, esperado []", l[1]["ordens"])
	}
	if m.status != nil {
		t.Fatalf("sem query o filtro deve ser vazio, veio %v", m.status)
	}
}

func TestPedidosListarFiltroStatus(t *testing.T) {
	casos := []struct {
		nome   string
		url    string
		status []string
	}{
		{"separado por vírgula", "/pedidos?status=pendente,em_producao", []string{"pendente", "em_producao"}},
		{"repetido", "/pedidos?status=pendente&status=atendido", []string{"pendente", "atendido"}},
		{"espaços e vazios", "/pedidos?status=%20pendente%20,,cancelado,", []string{"pendente", "cancelado"}},
		{"vazio", "/pedidos?status=", nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := &mockPedidos{}
			w := executar(t, http.MethodGet, "/pedidos", c.url, "", novoControllerPedidos(m).Listar)
			exigirStatus(t, w, http.StatusOK)
			if !reflect.DeepEqual(m.status, c.status) {
				t.Fatalf("status = %#v, esperado %#v", m.status, c.status)
			}
			if w.Body.String() != "[]" {
				t.Fatalf("lista vazia deveria ser [], veio %s", w.Body.String())
			}
		})
	}
}

func TestPedidosListarFiltroAtendivel(t *testing.T) {
	verdadeiro, falso := true, false
	casos := []struct {
		url       string
		atendivel *bool
	}{
		{"/pedidos", nil},
		{"/pedidos?status=aceito&atendivel=true", &verdadeiro},
		{"/pedidos?atendivel=false", &falso},
	}
	for _, c := range casos {
		m := &mockPedidos{}
		w := executar(t, http.MethodGet, "/pedidos", c.url, "", novoControllerPedidos(m).Listar)
		exigirStatus(t, w, http.StatusOK)
		if !reflect.DeepEqual(m.atendivel, c.atendivel) {
			t.Fatalf("%s: atendivel = %v, esperado %v", c.url, m.atendivel, c.atendivel)
		}
	}
}

func TestPedidosListarAtendivelInvalido(t *testing.T) {
	m := &mockPedidos{}
	w := executar(t, http.MethodGet, "/pedidos", "/pedidos?atendivel=talvez", "", novoControllerPedidos(m).Listar)
	exigirErroJSON(t, w, http.StatusBadRequest, "ATENDIVEL_INVALIDO")
	if m.chamado {
		t.Fatal("use case não deveria ser chamado")
	}
}

func TestPedidosListarErro(t *testing.T) {
	m := &mockPedidos{err: erro.RequisicaoInvalida("STATUS_INVALIDO", "x", erro.Detalhe{Campo: "status", Mensagem: "y"})}
	w := executar(t, http.MethodGet, "/pedidos", "/pedidos?status=x", "", novoControllerPedidos(m).Listar)
	if d := exigirErroJSON(t, w, http.StatusBadRequest, "STATUS_INVALIDO"); d["status"] != "y" {
		t.Fatalf("detalhes = %v", d)
	}
}

// --- Obter --- //

func TestPedidosObter(t *testing.T) {
	m := &mockPedidos{pedido: pedidoExemplo()}
	w := executar(t, http.MethodGet, "/pedidos/:numero", "/pedidos/PED-1001", "", novoControllerPedidos(m).Obter)
	exigirStatus(t, w, http.StatusOK)
	exigirChaves(t, objeto(t, w), chavesPedido...)
	if m.numero != "PED-1001" {
		t.Fatalf("número repassado = %q", m.numero)
	}
}

func TestPedidosObterNaoEncontrado(t *testing.T) {
	m := &mockPedidos{err: erro.NaoEncontrado("PEDIDO_NAO_ENCONTRADO", "x")}
	w := executar(t, http.MethodGet, "/pedidos/:numero", "/pedidos/PED-9999", "", novoControllerPedidos(m).Obter)
	exigirErroJSON(t, w, http.StatusNotFound, "PEDIDO_NAO_ENCONTRADO")
}

// --- Criar --- //

const corpoPedidoValido = `{
	"numero": "PED-0100", "cliente": "Loja Nova", "produto": "P001", "quantidade": 5,
	"data_pedido": "2026-11-11", "data_entrega": "2026-11-30", "prioridade": "alta", "status": "pendente"
}`

func TestPedidosCriar(t *testing.T) {
	m := &mockPedidos{pedido: pedidoExemplo()}
	w := executar(t, http.MethodPost, "/pedidos", "/pedidos", corpoPedidoValido, novoControllerPedidos(m).Criar)
	exigirStatus(t, w, http.StatusCreated)
	exigirChaves(t, objeto(t, w), chavesPedido...)

	n := m.novo
	if *n.Numero != "PED-0100" || n.Cliente != "Loja Nova" || n.Produto != "P001" || n.Quantidade != 5 ||
		n.Prioridade != "alta" || *n.Status != "pendente" {
		t.Fatalf("NovoPedido = %+v", n)
	}
	if !n.DataPedido.Equal(testutil.Data("2026-11-11")) || !n.DataEntrega.Equal(testutil.Data("2026-11-30")) {
		t.Fatalf("datas = %v / %v", n.DataPedido, n.DataEntrega)
	}
}

func TestPedidosCriarCamposOpcionais(t *testing.T) {
	casos := map[string]string{
		"ausentes": `{"cliente": "Loja", "produto": "P001", "quantidade": 5, "data_pedido": "2026-11-11",
			"data_entrega": "2026-11-30", "prioridade": "alta"}`,
		"nulos": `{"numero": null, "status": null, "cliente": "Loja", "produto": "P001", "quantidade": 5,
			"data_pedido": "2026-11-11", "data_entrega": "2026-11-30", "prioridade": "alta"}`,
	}
	for nome, corpo := range casos {
		t.Run(nome, func(t *testing.T) {
			m := &mockPedidos{pedido: pedidoExemplo()}
			w := executar(t, http.MethodPost, "/pedidos", "/pedidos", corpo, novoControllerPedidos(m).Criar)
			exigirStatus(t, w, http.StatusCreated)
			if m.novo.Numero != nil || m.novo.Status != nil {
				t.Fatalf("opcionais deveriam ser nil: %+v", m.novo)
			}
		})
	}
}

func TestPedidosCriarCamposObrigatorios(t *testing.T) {
	for _, corpo := range []string{`{}`, `{"cliente": null, "produto": null, "quantidade": null,
		"data_pedido": null, "data_entrega": null, "prioridade": null}`} {
		m := &mockPedidos{}
		w := executar(t, http.MethodPost, "/pedidos", "/pedidos", corpo, novoControllerPedidos(m).Criar)
		detalhes := exigirErroJSON(t, w, http.StatusBadRequest, "CAMPOS_INVALIDOS")
		for _, campo := range []string{"cliente", "produto", "quantidade", "data_pedido", "data_entrega", "prioridade"} {
			if detalhes[campo] != "obrigatório" {
				t.Errorf("detalhe de %s = %q", campo, detalhes[campo])
			}
		}
		if m.chamado {
			t.Fatal("não deveria chamar o use case")
		}
	}
}

func TestPedidosCriarTiposInvalidos(t *testing.T) {
	m := &mockPedidos{}
	corpo := `{"numero": 10, "cliente": 1, "produto": true, "quantidade": "cinco", "data_pedido": 20261111,
		"data_entrega": "2026-11-30", "prioridade": ["alta"], "status": 1}`
	w := executar(t, http.MethodPost, "/pedidos", "/pedidos", corpo, novoControllerPedidos(m).Criar)
	detalhes := exigirErroJSON(t, w, http.StatusBadRequest, "CAMPOS_INVALIDOS")
	for _, campo := range []string{"numero", "cliente", "produto", "quantidade", "data_pedido", "prioridade", "status"} {
		if detalhes[campo] != "tipo inválido" {
			t.Errorf("detalhe de %s = %q", campo, detalhes[campo])
		}
	}
	if len(detalhes) != 7 || m.chamado {
		t.Fatalf("detalhes = %v, chamado = %v", detalhes, m.chamado)
	}
}

func TestPedidosCriarQuantidadeFracionaria(t *testing.T) {
	m := &mockPedidos{}
	corpo := `{"cliente": "Loja", "produto": "P001", "quantidade": 2.5, "data_pedido": "2026-11-11",
		"data_entrega": "2026-11-30", "prioridade": "alta"}`
	w := executar(t, http.MethodPost, "/pedidos", "/pedidos", corpo, novoControllerPedidos(m).Criar)
	if d := exigirErroJSON(t, w, http.StatusBadRequest, "CAMPOS_INVALIDOS"); d["quantidade"] != "tipo inválido" {
		t.Fatalf("detalhes = %v", d)
	}
}

func TestPedidosCriarDataInvalida(t *testing.T) {
	m := &mockPedidos{}
	corpo := `{"cliente": "Loja", "produto": "P001", "quantidade": 5, "data_pedido": "11/11/2026",
		"data_entrega": "2026-02-30", "prioridade": "alta"}`
	w := executar(t, http.MethodPost, "/pedidos", "/pedidos", corpo, novoControllerPedidos(m).Criar)
	detalhes := exigirErroJSON(t, w, http.StatusBadRequest, "CAMPOS_INVALIDOS")
	if detalhes["data_pedido"] != "data inválida, use AAAA-MM-DD" || detalhes["data_entrega"] != "data inválida, use AAAA-MM-DD" || len(detalhes) != 2 {
		t.Fatalf("detalhes = %v", detalhes)
	}
}

func TestPedidosCriarJSONMalformado(t *testing.T) {
	for _, corpo := range []string{`{"cliente": `, `[]`, `"texto"`} {
		m := &mockPedidos{}
		w := executar(t, http.MethodPost, "/pedidos", "/pedidos", corpo, novoControllerPedidos(m).Criar)
		exigirErroJSON(t, w, http.StatusBadRequest, "JSON_INVALIDO")
	}
}

func TestPedidosCriarErroDoUseCase(t *testing.T) {
	casos := []struct {
		err    error
		status int
		codigo string
	}{
		{erro.RequisicaoInvalida("QUANTIDADE_INVALIDA", "x"), http.StatusBadRequest, "QUANTIDADE_INVALIDA"},
		{erro.Conflito("NUMERO_DUPLICADO", "x"), http.StatusConflict, "NUMERO_DUPLICADO"},
		{erro.RegraDeNegocio("PEDIDO_STATUS_INICIAL_INVALIDO", "x"), http.StatusUnprocessableEntity, "PEDIDO_STATUS_INICIAL_INVALIDO"},
		{errors.New("banco"), http.StatusInternalServerError, "ERRO_INTERNO"},
	}
	for _, c := range casos {
		t.Run(c.codigo, func(t *testing.T) {
			m := &mockPedidos{err: c.err}
			w := executar(t, http.MethodPost, "/pedidos", "/pedidos", corpoPedidoValido, novoControllerPedidos(m).Criar)
			exigirErroJSON(t, w, c.status, c.codigo)
		})
	}
}
