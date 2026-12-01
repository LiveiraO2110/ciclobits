package controller

import (
	"errors"
	"net/http"
	"testing"

	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/testutil"
)

// mockEstoque implementa os use cases de estoque usados pelo controller.
type mockEstoque struct {
	itens   []entity.EstoqueEntity
	item    entity.EstoqueEntity
	err     error
	chamado bool

	material   string
	quantidade float64
}

func (m *mockEstoque) Listar() ([]entity.EstoqueEntity, error) {
	m.chamado = true
	return m.itens, m.err
}

func (m *mockEstoque) Registrar(material string, quantidade float64) (entity.EstoqueEntity, error) {
	m.chamado, m.material, m.quantidade = true, material, quantidade
	return m.item, m.err
}

func estoqueExemplo() entity.EstoqueEntity {
	return entity.EstoqueEntity{
		Material:             entity.MaterialEntity{Codigo: "M001", Descricao: "Quadro alumínio"},
		QuantidadeDisponivel: 45.5,
		QuantidadeReservada:  2,
		EstoqueMinimo:        10,
		DataAtualizacao:      testutil.Data("2026-11-11"),
	}
}

var chavesEstoque = []string{
	"material", "descricao", "quantidade_disponivel", "quantidade_reservada",
	"estoque_minimo", "data_atualizacao", "saldo_livre",
}

// --- Listar --- //

func TestEstoqueListar(t *testing.T) {
	m := &mockEstoque{itens: []entity.EstoqueEntity{estoqueExemplo()}}
	w := executar(t, http.MethodGet, "/estoque", "/estoque", "", NewEstoqueController(m, m).Listar)
	exigirStatus(t, w, http.StatusOK)

	l := lista(t, w)
	if len(l) != 1 {
		t.Fatalf("esperava 1 item, veio %d", len(l))
	}
	e := l[0]
	exigirChaves(t, e, chavesEstoque...)
	esperado := map[string]any{
		"material": "M001", "descricao": "Quadro alumínio", "quantidade_disponivel": 45.5,
		"quantidade_reservada": 2.0, "estoque_minimo": 10.0, "data_atualizacao": "2026-11-11", "saldo_livre": 43.5,
	}
	for k, v := range esperado {
		if e[k] != v {
			t.Errorf("%s = %v, esperado %v", k, e[k], v)
		}
	}
}

func TestEstoqueListarVazio(t *testing.T) {
	m := &mockEstoque{}
	w := executar(t, http.MethodGet, "/estoque", "/estoque", "", NewEstoqueController(m, m).Listar)
	exigirStatus(t, w, http.StatusOK)
	if w.Body.String() != "[]" {
		t.Fatalf("lista vazia deveria ser [], veio %s", w.Body.String())
	}
}

func TestEstoqueListarErro(t *testing.T) {
	m := &mockEstoque{err: errors.New("falha no banco")}
	w := executar(t, http.MethodGet, "/estoque", "/estoque", "", NewEstoqueController(m, m).Listar)
	exigirErroJSON(t, w, http.StatusInternalServerError, "ERRO_INTERNO")
}

// --- Registrar entrada --- //

const rotaEntrada = "/estoque/:material/entrada"

func TestEstoqueRegistrarEntrada(t *testing.T) {
	m := &mockEstoque{item: estoqueExemplo()}
	w := executar(t, http.MethodPost, rotaEntrada, "/estoque/M001/entrada", `{"quantidade": 12.5}`,
		NewEstoqueController(m, m).RegistrarEntrada)
	exigirStatus(t, w, http.StatusOK)
	if m.material != "M001" || m.quantidade != 12.5 {
		t.Fatalf("repassado %q / %v", m.material, m.quantidade)
	}
	e := objeto(t, w)
	exigirChaves(t, e, chavesEstoque...)
	if e["material"] != "M001" || e["quantidade_disponivel"] != 45.5 || e["saldo_livre"] != 43.5 {
		t.Fatalf("estoque = %v", e)
	}
}

func TestEstoqueRegistrarEntradaRequisicaoInvalida(t *testing.T) {
	casos := []struct {
		nome   string
		corpo  string
		codigo string
		campo  string
	}{
		{"JSON malformado", `{"quantidade": `, "JSON_INVALIDO", ""},
		{"tipo errado", `{"quantidade": "dez"}`, "JSON_INVALIDO", ""},
		{"sem quantidade", `{}`, "CAMPOS_INVALIDOS", "quantidade"},
		{"quantidade nula", `{"quantidade": null}`, "CAMPOS_INVALIDOS", "quantidade"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := &mockEstoque{}
			w := executar(t, http.MethodPost, rotaEntrada, "/estoque/M001/entrada", c.corpo,
				NewEstoqueController(m, m).RegistrarEntrada)
			detalhes := exigirErroJSON(t, w, http.StatusBadRequest, c.codigo)
			if c.campo != "" && detalhes[c.campo] != "obrigatório" {
				t.Fatalf("detalhes = %v", detalhes)
			}
			if m.chamado {
				t.Fatal("não deveria chamar o use case")
			}
		})
	}
}

func TestEstoqueRegistrarEntradaSemCorpo(t *testing.T) {
	m := &mockEstoque{}
	w := executar(t, http.MethodPost, rotaEntrada, "/estoque/M001/entrada", "", NewEstoqueController(m, m).RegistrarEntrada)
	exigirErroJSON(t, w, http.StatusBadRequest, "JSON_INVALIDO")
	if m.chamado {
		t.Fatal("não deveria chamar o use case")
	}
}

func TestEstoqueRegistrarEntradaErroDoUseCase(t *testing.T) {
	casos := []struct {
		err    error
		status int
		codigo string
	}{
		{erro.RequisicaoInvalida("QUANTIDADE_INVALIDA", "x", erro.Detalhe{Campo: "quantidade", Mensagem: "y"}), http.StatusBadRequest, "QUANTIDADE_INVALIDA"},
		{erro.NaoEncontrado("MATERIAL_NAO_ENCONTRADO", "x"), http.StatusNotFound, "MATERIAL_NAO_ENCONTRADO"},
		{errors.New("falha"), http.StatusInternalServerError, "ERRO_INTERNO"},
	}
	for _, c := range casos {
		t.Run(c.codigo, func(t *testing.T) {
			m := &mockEstoque{err: c.err}
			w := executar(t, http.MethodPost, rotaEntrada, "/estoque/M999/entrada", `{"quantidade": 0}`,
				NewEstoqueController(m, m).RegistrarEntrada)
			exigirErroJSON(t, w, c.status, c.codigo)
			if !m.chamado || m.material != "M999" {
				t.Fatalf("use case deveria ser chamado com M999, chamado=%v material=%q", m.chamado, m.material)
			}
		})
	}
}
