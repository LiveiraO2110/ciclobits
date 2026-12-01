package controller

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"ciclobits/internal/app/erro"
	"ciclobits/internal/testutil"

	"github.com/gin-gonic/gin"
)

func responderCom(err error) gin.HandlerFunc {
	return func(c *gin.Context) { responderErro(c, err) }
}

func TestResponderErroDeAplicacao(t *testing.T) {
	casos := []struct {
		err    *erro.Erro
		status int
	}{
		{erro.RequisicaoInvalida("CAMPOS_INVALIDOS", "inválido", erro.Detalhe{Campo: "quantidade", Mensagem: "obrigatório"}), http.StatusBadRequest},
		{erro.NaoEncontrado("ORDEM_NAO_ENCONTRADA", "não encontrada"), http.StatusNotFound},
		{erro.Conflito("NUMERO_DUPLICADO", "duplicado"), http.StatusConflict},
		{erro.RegraDeNegocio("LOTE_MINIMO_NAO_ATINGIDO", "lote", erro.Detalhe{Campo: "quantidade_planejada", Mensagem: "mínimo 10"}), http.StatusUnprocessableEntity},
	}
	for _, c := range casos {
		t.Run(c.err.Codigo, func(t *testing.T) {
			w := executar(t, http.MethodGet, "/x", "/x", "", responderCom(c.err))
			detalhes := exigirErroJSON(t, w, c.status, c.err.Codigo)
			if objeto(t, w)["mensagem"] != c.err.Mensagem {
				t.Fatalf("mensagem = %v", objeto(t, w)["mensagem"])
			}
			if len(detalhes) != len(c.err.Detalhes) {
				t.Fatalf("detalhes = %v, esperado %+v", detalhes, c.err.Detalhes)
			}
			for _, d := range c.err.Detalhes {
				if detalhes[d.Campo] != d.Mensagem {
					t.Fatalf("detalhe %s = %q, esperado %q", d.Campo, detalhes[d.Campo], d.Mensagem)
				}
			}
		})
	}
}

func TestResponderErroSemDetalhesOmiteOCampo(t *testing.T) {
	w := executar(t, http.MethodGet, "/x", "/x", "", responderCom(erro.NaoEncontrado("X", "y")))
	exigirChaves(t, objeto(t, w), "codigo", "mensagem")
}

func TestResponderErroEmbrulhado(t *testing.T) {
	err := fmt.Errorf("contexto: %w", erro.Conflito("NUMERO_DUPLICADO", "duplicado"))
	w := executar(t, http.MethodGet, "/x", "/x", "", responderCom(err))
	exigirErroJSON(t, w, http.StatusConflict, "NUMERO_DUPLICADO")
}

func TestResponderErroGenericoVira500(t *testing.T) {
	w := executar(t, http.MethodGet, "/x", "/x", "", responderCom(errors.New("senha do banco vazou")))
	exigirErroJSON(t, w, http.StatusInternalServerError, "ERRO_INTERNO")
	if objeto(t, w)["mensagem"] != "Erro interno ao processar a requisição." {
		t.Fatalf("a mensagem interna não deve vazar: %s", w.Body.String())
	}
}

func TestLerJSONMalformado(t *testing.T) {
	h := func(c *gin.Context) {
		var destino struct{ A int }
		if lerJSON(c, &destino) {
			c.JSON(http.StatusOK, gin.H{"a": destino.A})
		}
	}
	w := executar(t, http.MethodPost, "/x", "/x", `{"A": `, h)
	exigirErroJSON(t, w, http.StatusBadRequest, "JSON_INVALIDO")

	w = executar(t, http.MethodPost, "/x", "/x", `{"A": 3}`, h)
	exigirStatus(t, w, http.StatusOK)
}

func TestCamposData(t *testing.T) {
	casos := []struct {
		nome        string
		valor       *string
		obrigatoria bool
		esperaData  bool
		detalhe     string
	}{
		{"válida", testutil.Ptr("2026-11-20"), true, true, ""},
		{"formato inválido", testutil.Ptr("20/11/2026"), true, false, "data inválida, use AAAA-MM-DD"},
		{"data inexistente", testutil.Ptr("2026-02-30"), false, false, "data inválida, use AAAA-MM-DD"},
		{"ausente obrigatória", nil, true, false, "obrigatório"},
		{"ausente opcional", nil, false, false, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			v := campos{}
			d := v.data("data", c.valor, c.obrigatoria)
			if (d != nil) != c.esperaData {
				t.Fatalf("data = %v, esperava data: %v", d, c.esperaData)
			}
			if c.esperaData && !d.Equal(testutil.Data(*c.valor)) {
				t.Fatalf("data = %v", d)
			}
			if c.detalhe == "" {
				if v.erro() != nil {
					t.Fatalf("não esperava erro: %+v", v.detalhes)
				}
				return
			}
			e := testutil.ExigirErro(t, v.erro(), http.StatusBadRequest, "CAMPOS_INVALIDOS")
			if len(e.Detalhes) != 1 || e.Detalhes[0].Campo != "data" || e.Detalhes[0].Mensagem != c.detalhe {
				t.Fatalf("detalhes = %+v", e.Detalhes)
			}
		})
	}
}

func TestCamposObrigatorioAcumula(t *testing.T) {
	v := campos{}
	v.obrigatorio("a", true)
	v.obrigatorio("b", false)
	v.obrigatorio("c", false)
	e := testutil.ExigirErro(t, v.erro(), http.StatusBadRequest, "CAMPOS_INVALIDOS")
	if len(e.Detalhes) != 2 || e.Detalhes[0].Campo != "b" || e.Detalhes[1].Campo != "c" {
		t.Fatalf("detalhes = %+v", e.Detalhes)
	}
}
