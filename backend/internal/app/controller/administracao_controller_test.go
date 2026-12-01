package controller

import (
	"errors"
	"net/http"
	"testing"
)

type mockRestaurador struct {
	err     error
	chamado int
}

func (m *mockRestaurador) Restaurar() error {
	m.chamado++
	return m.err
}

func TestAdministracaoRestaurar_Sucesso(t *testing.T) {
	m := &mockRestaurador{}
	ctrl := NewAdministracaoController(m)

	w := executar(t, http.MethodPost, "/admin/restaurar-dados", "/admin/restaurar-dados", "", ctrl.Restaurar)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, esperado 204; corpo: %s", w.Code, w.Body.String())
	}
	if w.Body.Len() != 0 {
		t.Fatalf("204 não deve ter corpo, veio: %q", w.Body.String())
	}
	if m.chamado != 1 {
		t.Fatalf("use case chamado %d vezes, esperado 1", m.chamado)
	}
}

func TestAdministracaoRestaurar_ErroInterno(t *testing.T) {
	m := &mockRestaurador{err: errors.New("banco")}
	ctrl := NewAdministracaoController(m)

	w := executar(t, http.MethodPost, "/admin/restaurar-dados", "/admin/restaurar-dados", "", ctrl.Restaurar)

	exigirErroJSON(t, w, http.StatusInternalServerError, "ERRO_INTERNO")
}
