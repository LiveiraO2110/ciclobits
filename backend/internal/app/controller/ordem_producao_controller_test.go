package controller

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/testutil"
)

func ordemExemplo() entity.OrdemProducaoEntity {
	return entity.OrdemProducaoEntity{
		Numero:        "OP-0001",
		LinhaProducao: entity.LinhaProducaoEntity{Codigo: "L1"},
		Produto:       entity.ProdutoEntity{Codigo: "P001", Descricao: "Bicicleta Urbana"},
		Pedido: &entity.PedidoEntity{
			Numero: "PV-002", Cliente: "Loja B", DataEntrega: testutil.Data("2026-11-15"),
		},
		Prioridade:           "alta",
		SequenciaProgramacao: 1,
		QuantidadePlanejada:  8,
		QuantidadeProduzida:  3,
		DataEmissao:          testutil.Data("2026-11-02"),
		DataInicioPrevista:   testutil.Data("2026-11-03"),
		DataFimPrevista:      testutil.Data("2026-11-10"),
		Status:               "em_producao",
		Atrasada:             true,
		DiasDeFolga:          testutil.Ptr(5),
	}
}

var chavesOrdem = []string{
	"numero", "produto", "produto_descricao", "pedido", "cliente", "data_entrega_pedido", "prioridade", "linha",
	"sequencia_programacao", "quantidade_planejada", "quantidade_produzida", "quantidade_refugada", "data_emissao",
	"data_inicio_prevista", "data_fim_prevista", "data_conclusao", "status", "observacao", "quantidade_restante",
	"percentual_produzido", "atrasada", "dias_de_folga", "aviso_material",
}

// --- Listar --- //

func TestOrdensListar(t *testing.T) {
	m := &mockOrdens{ordens: []entity.OrdemProducaoEntity{ordemExemplo()}}
	w := executar(t, http.MethodGet, "/ordens-producao", "/ordens-producao", "", novoControllerOrdens(m).Listar)
	exigirStatus(t, w, http.StatusOK)

	l := lista(t, w)
	if len(l) != 1 {
		t.Fatalf("esperava 1 ordem, veio %d", len(l))
	}
	o := l[0]
	exigirChaves(t, o, chavesOrdem...)
	esperado := map[string]any{
		"numero": "OP-0001", "produto": "P001", "pedido": "PV-002", "cliente": "Loja B", "data_entrega_pedido": "2026-11-15",
		"linha": "L1", "data_fim_prevista": "2026-11-10", "data_conclusao": nil, "observacao": nil,
		"quantidade_restante": 5.0, "percentual_produzido": 37.0, "atrasada": true, "dias_de_folga": 5.0, "aviso_material": nil,
	}
	for k, v := range esperado {
		if o[k] != v {
			t.Errorf("%s = %v, esperado %v", k, o[k], v)
		}
	}
	if !reflect.DeepEqual(m.filtro, repository.FiltroOrdens{}) {
		t.Fatalf("sem query o filtro deve ser vazio, veio %+v", m.filtro)
	}
}

func TestOrdensListarFiltros(t *testing.T) {
	casos := []struct {
		nome   string
		url    string
		filtro repository.FiltroOrdens
	}{
		{"linha e pedido", "/ordens-producao?linha=L1&pedido=PV-001", repository.FiltroOrdens{Linha: "L1", Pedido: "PV-001"}},
		{"status separado por vírgula", "/ordens-producao?status=planejada,liberada", repository.FiltroOrdens{Status: []string{"planejada", "liberada"}}},
		{"status repetido", "/ordens-producao?status=planejada&status=em_producao", repository.FiltroOrdens{Status: []string{"planejada", "em_producao"}}},
		{"status com espaços e vazios", "/ordens-producao?status=%20planejada%20,,liberada,", repository.FiltroOrdens{Status: []string{"planejada", "liberada"}}},
		{"status vazio", "/ordens-producao?status=", repository.FiltroOrdens{}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := &mockOrdens{}
			w := executar(t, http.MethodGet, "/ordens-producao", c.url, "", novoControllerOrdens(m).Listar)
			exigirStatus(t, w, http.StatusOK)
			if !reflect.DeepEqual(m.filtro, c.filtro) {
				t.Fatalf("filtro = %+v, esperado %+v", m.filtro, c.filtro)
			}
			if w.Body.String() != "[]" {
				t.Fatalf("lista vazia deveria ser [], veio %s", w.Body.String())
			}
		})
	}
}

func TestOrdensListarErro(t *testing.T) {
	m := &mockOrdens{err: erro.RequisicaoInvalida("STATUS_INVALIDO", "x", erro.Detalhe{Campo: "status", Mensagem: "y"})}
	w := executar(t, http.MethodGet, "/ordens-producao", "/ordens-producao?status=x", "", novoControllerOrdens(m).Listar)
	detalhes := exigirErroJSON(t, w, http.StatusBadRequest, "STATUS_INVALIDO")
	if detalhes["status"] != "y" {
		t.Fatalf("detalhes = %v", detalhes)
	}
}

// --- Criar --- //

const corpoOrdemValida = `{
	"numero": "OP-0100", "produto": "P001", "pedido": "PV-001", "quantidade_planejada": 5,
	"linha": "L2", "prioridade": "alta", "data_inicio_prevista": "2026-11-20",
	"data_fim_prevista": "2026-11-25", "observacao": "urgente"
}`

func TestOrdensCriar(t *testing.T) {
	m := &mockOrdens{ordem: ordemExemplo()}
	w := executar(t, http.MethodPost, "/ordens-producao", "/ordens-producao", corpoOrdemValida, novoControllerOrdens(m).Criar)
	exigirStatus(t, w, http.StatusCreated)
	exigirChaves(t, objeto(t, w), chavesOrdem...)

	n := m.nova
	if *n.Numero != "OP-0100" || n.Produto != "P001" || *n.Pedido != "PV-001" || n.QuantidadePlanejada != 5 ||
		n.Linha != "L2" || n.Prioridade != "alta" || *n.Observacao != "urgente" {
		t.Fatalf("NovaOrdem = %+v", n)
	}
	if !n.DataInicioPrevista.Equal(testutil.Data("2026-11-20")) || !n.DataFimPrevista.Equal(testutil.Data("2026-11-25")) {
		t.Fatalf("datas = %v / %v", n.DataInicioPrevista, n.DataFimPrevista)
	}
}

func TestOrdensCriarCamposOpcionais(t *testing.T) {
	m := &mockOrdens{ordem: ordemExemplo()}
	corpo := `{"produto": "P001", "quantidade_planejada": 5, "linha": "L2", "prioridade": "alta",
		"data_inicio_prevista": "2026-11-20", "data_fim_prevista": "2026-11-25"}`
	w := executar(t, http.MethodPost, "/ordens-producao", "/ordens-producao", corpo, novoControllerOrdens(m).Criar)
	exigirStatus(t, w, http.StatusCreated)
	if m.nova.Numero != nil || m.nova.Pedido != nil || m.nova.Observacao != nil {
		t.Fatalf("opcionais deveriam ser nil: %+v", m.nova)
	}
}

func TestOrdensCriarCamposObrigatorios(t *testing.T) {
	m := &mockOrdens{}
	w := executar(t, http.MethodPost, "/ordens-producao", "/ordens-producao", `{}`, novoControllerOrdens(m).Criar)
	detalhes := exigirErroJSON(t, w, http.StatusBadRequest, "CAMPOS_INVALIDOS")
	for _, campo := range []string{"produto", "quantidade_planejada", "linha", "prioridade", "data_inicio_prevista", "data_fim_prevista"} {
		if detalhes[campo] != "obrigatório" {
			t.Errorf("detalhe de %s = %q", campo, detalhes[campo])
		}
	}
	if m.chamado {
		t.Fatal("não deveria chamar o use case")
	}
}

func TestOrdensCriarDataInvalida(t *testing.T) {
	m := &mockOrdens{}
	corpo := `{"produto": "P001", "quantidade_planejada": 5, "linha": "L2", "prioridade": "alta",
		"data_inicio_prevista": "20/11/2026", "data_fim_prevista": "2026-11-25"}`
	w := executar(t, http.MethodPost, "/ordens-producao", "/ordens-producao", corpo, novoControllerOrdens(m).Criar)
	detalhes := exigirErroJSON(t, w, http.StatusBadRequest, "CAMPOS_INVALIDOS")
	if detalhes["data_inicio_prevista"] != "data inválida, use AAAA-MM-DD" || len(detalhes) != 1 {
		t.Fatalf("detalhes = %v", detalhes)
	}
}

func TestOrdensCriarJSONMalformado(t *testing.T) {
	m := &mockOrdens{}
	w := executar(t, http.MethodPost, "/ordens-producao", "/ordens-producao", `{"produto": 1}`, novoControllerOrdens(m).Criar)
	exigirErroJSON(t, w, http.StatusBadRequest, "JSON_INVALIDO")
}

func TestOrdensCriarErroDoUseCase(t *testing.T) {
	casos := []struct {
		err    error
		status int
		codigo string
	}{
		{erro.Conflito("NUMERO_DUPLICADO", "x"), http.StatusConflict, "NUMERO_DUPLICADO"},
		{erro.RegraDeNegocio("LOTE_MINIMO_NAO_ATINGIDO", "x", erro.Detalhe{Campo: "quantidade_planejada", Mensagem: "mínimo 10"}), http.StatusUnprocessableEntity, "LOTE_MINIMO_NAO_ATINGIDO"},
		{errors.New("banco"), http.StatusInternalServerError, "ERRO_INTERNO"},
	}
	for _, c := range casos {
		t.Run(c.codigo, func(t *testing.T) {
			m := &mockOrdens{err: c.err}
			w := executar(t, http.MethodPost, "/ordens-producao", "/ordens-producao", corpoOrdemValida, novoControllerOrdens(m).Criar)
			exigirErroJSON(t, w, c.status, c.codigo)
		})
	}
}

// --- Obter --- //

func TestOrdensObter(t *testing.T) {
	m := &mockOrdens{ordem: ordemExemplo()}
	w := executar(t, http.MethodGet, "/ordens-producao/:numero", "/ordens-producao/OP-0001", "", novoControllerOrdens(m).Obter)
	exigirStatus(t, w, http.StatusOK)
	if m.numero != "OP-0001" || objeto(t, w)["numero"] != "OP-0001" {
		t.Fatalf("número repassado %q, corpo %s", m.numero, w.Body.String())
	}
}

func TestOrdensObterNaoEncontrada(t *testing.T) {
	m := &mockOrdens{err: erro.NaoEncontrado("ORDEM_NAO_ENCONTRADA", "x")}
	w := executar(t, http.MethodGet, "/ordens-producao/:numero", "/ordens-producao/OP-9", "", novoControllerOrdens(m).Obter)
	exigirErroJSON(t, w, http.StatusNotFound, "ORDEM_NAO_ENCONTRADA")
}

// --- Editar --- //

func editar(t *testing.T, m *mockOrdens, corpo string) map[string]any {
	t.Helper()
	w := executar(t, http.MethodPatch, "/ordens-producao/:numero", "/ordens-producao/OP-0001", corpo, novoControllerOrdens(m).Editar)
	exigirStatus(t, w, http.StatusOK)
	return objeto(t, w)
}

func TestOrdensEditarTodosOsCampos(t *testing.T) {
	m := &mockOrdens{ordem: ordemExemplo()}
	corpo := editar(t, m, `{
		"prioridade": "baixa", "linha": "L2", "sequencia_programacao": 3, "status": "liberada",
		"data_inicio_prevista": "2026-11-20", "data_fim_prevista": "2026-11-21", "observacao": "nota",
		"quantidade_produzida": 999, "desconhecido": true
	}`)
	if corpo["numero"] != "OP-0001" {
		t.Fatalf("corpo = %v", corpo)
	}
	a := m.alteracao
	if m.numero != "OP-0001" || *a.Prioridade != "baixa" || *a.Linha != "L2" || *a.SequenciaProgramacao != 3 || *a.Status != "liberada" {
		t.Fatalf("alteração = %+v", a)
	}
	if !a.DataInicioPrevista.Equal(testutil.Data("2026-11-20")) || !a.DataFimPrevista.Equal(testutil.Data("2026-11-21")) {
		t.Fatalf("datas = %v / %v", a.DataInicioPrevista, a.DataFimPrevista)
	}
	if !a.ObservacaoInformada || *a.Observacao != "nota" {
		t.Fatalf("observação = %v / %v", a.ObservacaoInformada, a.Observacao)
	}
}

func TestOrdensEditarSoUmCampo(t *testing.T) {
	m := &mockOrdens{ordem: ordemExemplo()}
	editar(t, m, `{"prioridade": "alta"}`)
	a := m.alteracao
	if a.Linha != nil || a.SequenciaProgramacao != nil || a.Status != nil || a.DataInicioPrevista != nil ||
		a.DataFimPrevista != nil || a.ObservacaoInformada {
		t.Fatalf("campos não enviados deveriam ficar nulos: %+v", a)
	}
}

func TestOrdensEditarObservacaoNulaLimpa(t *testing.T) {
	m := &mockOrdens{ordem: ordemExemplo()}
	editar(t, m, `{"observacao": null}`)
	if !m.alteracao.ObservacaoInformada || m.alteracao.Observacao != nil {
		t.Fatalf("observação null deveria limpar: %+v", m.alteracao)
	}
}

func TestOrdensEditarRequisicaoInvalida(t *testing.T) {
	casos := []struct {
		nome     string
		corpo    string
		codigo   string
		detalhes map[string]string
	}{
		{"JSON malformado", `{"prioridade": `, "JSON_INVALIDO", nil},
		{"corpo não é objeto", `[1, 2]`, "JSON_INVALIDO", nil},
		{"corpo vazio", `{}`, "CAMPOS_INVALIDOS", map[string]string{"": "informe ao menos um campo para alterar"}},
		{"tipo inválido", `{"prioridade": 1, "sequencia_programacao": "x"}`, "CAMPOS_INVALIDOS",
			map[string]string{"prioridade": "tipo inválido", "sequencia_programacao": "tipo inválido"}},
		{"nulos não permitidos", `{"prioridade": null, "linha": null, "sequencia_programacao": null, "status": null, "data_inicio_prevista": null, "data_fim_prevista": null}`,
			"CAMPOS_INVALIDOS", map[string]string{
				"prioridade": "não pode ser nulo", "linha": "não pode ser nulo", "sequencia_programacao": "não pode ser nulo",
				"status": "não pode ser nulo", "data_inicio_prevista": "não pode ser nulo", "data_fim_prevista": "não pode ser nulo",
			}},
		{"data inválida", `{"data_fim_prevista": "2026-13-01"}`, "CAMPOS_INVALIDOS",
			map[string]string{"data_fim_prevista": "data inválida, use AAAA-MM-DD"}},
		{"data com tipo inválido", `{"data_inicio_prevista": 20261120}`, "CAMPOS_INVALIDOS",
			map[string]string{"data_inicio_prevista": "tipo inválido"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := &mockOrdens{}
			w := executar(t, http.MethodPatch, "/ordens-producao/:numero", "/ordens-producao/OP-0001", c.corpo, novoControllerOrdens(m).Editar)
			detalhes := exigirErroJSON(t, w, http.StatusBadRequest, c.codigo)
			if c.detalhes != nil && !reflect.DeepEqual(detalhes, c.detalhes) {
				t.Fatalf("detalhes = %v, esperado %v", detalhes, c.detalhes)
			}
			if m.chamado {
				t.Fatal("não deveria chamar o use case")
			}
		})
	}
}

// Só campos desconhecidos/readOnly contam como "informados" e chegam ao use case vazios.
func TestOrdensEditarSoCamposIgnorados(t *testing.T) {
	m := &mockOrdens{ordem: ordemExemplo()}
	w := executar(t, http.MethodPatch, "/ordens-producao/:numero", "/ordens-producao/OP-0001", `{"atrasada": true}`, novoControllerOrdens(m).Editar)
	detalhes := exigirErroJSON(t, w, http.StatusBadRequest, "CAMPOS_INVALIDOS")
	if detalhes[""] != "informe ao menos um campo para alterar" {
		t.Fatalf("detalhes = %v", detalhes)
	}
}

func TestOrdensEditarErroDoUseCase(t *testing.T) {
	m := &mockOrdens{err: erro.RegraDeNegocio("TRANSICAO_DE_STATUS_INVALIDA", "x", erro.Detalhe{Campo: "status", Mensagem: "transição não permitida"})}
	w := executar(t, http.MethodPatch, "/ordens-producao/:numero", "/ordens-producao/OP-0001", `{"status": "concluida"}`, novoControllerOrdens(m).Editar)
	detalhes := exigirErroJSON(t, w, http.StatusUnprocessableEntity, "TRANSICAO_DE_STATUS_INVALIDA")
	if detalhes["status"] != "transição não permitida" {
		t.Fatalf("detalhes = %v", detalhes)
	}
}

// --- Apontamentos --- //

func TestOrdensListarApontamentos(t *testing.T) {
	m := &mockOrdens{apontamentos: []entity.ApontamentoEntity{
		{ID: 7, OrdemProducaoNumero: "OP-0001", Data: testutil.Data("2026-11-04"), QuantidadeProduzida: 2, QuantidadeRefugada: 1},
	}}
	w := executar(t, http.MethodGet, "/ordens-producao/:numero/apontamentos", "/ordens-producao/OP-0001/apontamentos", "",
		novoControllerOrdens(m).ListarApontamentos)
	exigirStatus(t, w, http.StatusOK)
	if m.numero != "OP-0001" {
		t.Fatalf("número repassado = %q", m.numero)
	}
	l := lista(t, w)
	exigirChaves(t, l[0], "id", "ordem", "data", "quantidade_produzida", "quantidade_refugada")
	if l[0]["id"] != 7.0 || l[0]["ordem"] != "OP-0001" || l[0]["data"] != "2026-11-04" {
		t.Fatalf("apontamento = %v", l[0])
	}
}

func TestOrdensListarApontamentosVazioEErro(t *testing.T) {
	w := executar(t, http.MethodGet, "/ordens-producao/:numero/apontamentos", "/ordens-producao/OP-0002/apontamentos", "",
		novoControllerOrdens(&mockOrdens{}).ListarApontamentos)
	exigirStatus(t, w, http.StatusOK)
	if w.Body.String() != "[]" {
		t.Fatalf("corpo = %s, esperado []", w.Body.String())
	}

	m := &mockOrdens{err: erro.NaoEncontrado("ORDEM_NAO_ENCONTRADA", "x")}
	w = executar(t, http.MethodGet, "/ordens-producao/:numero/apontamentos", "/ordens-producao/OP-9/apontamentos", "",
		novoControllerOrdens(m).ListarApontamentos)
	exigirErroJSON(t, w, http.StatusNotFound, "ORDEM_NAO_ENCONTRADA")
}

func registrar(m *mockOrdens, t *testing.T, corpo string) map[string]any {
	t.Helper()
	w := executar(t, http.MethodPost, "/ordens-producao/:numero/apontamentos", "/ordens-producao/OP-0001/apontamentos", corpo,
		novoControllerOrdens(m).RegistrarApontamento)
	exigirStatus(t, w, http.StatusCreated)
	return objeto(t, w)
}

func TestOrdensRegistrarApontamento(t *testing.T) {
	m := &mockOrdens{ordem: ordemExemplo()}
	corpo := registrar(m, t, `{"data": "2026-11-12", "quantidade_produzida": 4, "quantidade_refugada": 1}`)
	exigirChaves(t, corpo, chavesOrdem...)
	a := m.apontamento
	if m.numero != "OP-0001" || !a.Data.Equal(testutil.Data("2026-11-12")) || a.QuantidadeProduzida != 4 || a.QuantidadeRefugada != 1 {
		t.Fatalf("apontamento = %+v", a)
	}
}

func TestOrdensRegistrarApontamentoRefugoPadraoZero(t *testing.T) {
	m := &mockOrdens{ordem: ordemExemplo()}
	registrar(m, t, `{"data": "2026-11-12", "quantidade_produzida": 4}`)
	if m.apontamento.QuantidadeRefugada != 0 {
		t.Fatalf("refugo padrão = %d, esperado 0", m.apontamento.QuantidadeRefugada)
	}
}

func TestOrdensRegistrarApontamentoRequisicaoInvalida(t *testing.T) {
	casos := []struct {
		nome     string
		corpo    string
		codigo   string
		detalhes map[string]string
	}{
		{"JSON malformado", `{`, "JSON_INVALIDO", nil},
		{"sem campos", `{}`, "CAMPOS_INVALIDOS", map[string]string{"data": "obrigatório", "quantidade_produzida": "obrigatório"}},
		{"data inválida", `{"data": "ontem", "quantidade_produzida": 1}`, "CAMPOS_INVALIDOS", map[string]string{"data": "data inválida, use AAAA-MM-DD"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := &mockOrdens{}
			w := executar(t, http.MethodPost, "/ordens-producao/:numero/apontamentos", "/ordens-producao/OP-0001/apontamentos", c.corpo,
				novoControllerOrdens(m).RegistrarApontamento)
			detalhes := exigirErroJSON(t, w, http.StatusBadRequest, c.codigo)
			if c.detalhes != nil && !reflect.DeepEqual(detalhes, c.detalhes) {
				t.Fatalf("detalhes = %v, esperado %v", detalhes, c.detalhes)
			}
			if m.chamado {
				t.Fatal("não deveria chamar o use case")
			}
		})
	}
}

func TestOrdensRegistrarApontamentoErroDoUseCase(t *testing.T) {
	m := &mockOrdens{err: erro.RegraDeNegocio("QUANTIDADE_EXCEDE_RESTANTE", "x")}
	w := executar(t, http.MethodPost, "/ordens-producao/:numero/apontamentos", "/ordens-producao/OP-0001/apontamentos",
		`{"data": "2026-11-12", "quantidade_produzida": 40}`, novoControllerOrdens(m).RegistrarApontamento)
	exigirErroJSON(t, w, http.StatusUnprocessableEntity, "QUANTIDADE_EXCEDE_RESTANTE")
}
