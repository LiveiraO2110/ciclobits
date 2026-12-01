package testutil

import (
	"errors"
	"testing"

	"ciclobits/internal/app/erro"
)

// ExigirErro falha o teste se err não for um *erro.Erro com o status e o código esperados.
func ExigirErro(t testing.TB, err error, status int, codigo string) *erro.Erro {
	t.Helper()
	var e *erro.Erro
	if !errors.As(err, &e) {
		t.Fatalf("esperava *erro.Erro %d %s, veio %T: %v", status, codigo, err, err)
	}
	if e.Status != status || e.Codigo != codigo {
		t.Fatalf("esperava erro %d %s, veio %d %s (%s)", status, codigo, e.Status, e.Codigo, e.Mensagem)
	}
	return e
}

// ExigirCampoNoDetalhe falha o teste se nenhum detalhe do erro se referir ao campo.
func ExigirCampoNoDetalhe(t testing.TB, e *erro.Erro, campo string) {
	t.Helper()
	for _, d := range e.Detalhes {
		if d.Campo == campo {
			return
		}
	}
	t.Fatalf("esperava detalhe para o campo %q, veio %+v", campo, e.Detalhes)
}
