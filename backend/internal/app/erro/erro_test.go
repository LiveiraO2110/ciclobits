package erro

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

func TestConstrutores(t *testing.T) {
	d := Detalhe{Campo: "quantidade", Mensagem: "obrigatório"}
	casos := []struct {
		nome     string
		e        *Erro
		status   int
		detalhes []Detalhe
	}{
		{"RequisicaoInvalida", RequisicaoInvalida("CAMPOS_INVALIDOS", "msg", d), http.StatusBadRequest, []Detalhe{d}},
		{"RequisicaoInvalida sem detalhes", RequisicaoInvalida("JSON_INVALIDO", "msg"), http.StatusBadRequest, nil},
		{"NaoEncontrado", NaoEncontrado("X_NAO_ENCONTRADO", "msg"), http.StatusNotFound, nil},
		{"Conflito", Conflito("NUMERO_DUPLICADO", "msg"), http.StatusConflict, nil},
		{"RegraDeNegocio", RegraDeNegocio("LOTE_MINIMO", "msg", d, d), http.StatusUnprocessableEntity, []Detalhe{d, d}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if c.e.Status != c.status {
				t.Errorf("Status = %d, esperado %d", c.e.Status, c.status)
			}
			if c.e.Mensagem != "msg" || c.e.Codigo == "" {
				t.Errorf("código/mensagem errados: %+v", c.e)
			}
			if len(c.detalhes) == 0 && len(c.e.Detalhes) != 0 || len(c.detalhes) > 0 && !reflect.DeepEqual(c.e.Detalhes, c.detalhes) {
				t.Errorf("Detalhes = %+v, esperado %+v", c.e.Detalhes, c.detalhes)
			}
		})
	}
}

func TestErroImplementaError(t *testing.T) {
	var err error = Conflito("NUMERO_DUPLICADO", "Já existe uma ordem com o número OP-0001.")
	if err.Error() != "Já existe uma ordem com o número OP-0001." {
		t.Fatalf("Error() = %q", err.Error())
	}

	// Pode ser recuperado com errors.As mesmo embrulhado.
	embrulhado := fmt.Errorf("criar ordem: %w", err)
	var e *Erro
	if !errors.As(embrulhado, &e) || e.Codigo != "NUMERO_DUPLICADO" || e.Status != http.StatusConflict {
		t.Fatalf("errors.As falhou: %+v", e)
	}
}
