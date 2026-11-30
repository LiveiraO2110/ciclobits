package controller

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/erro"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// responderErro converte o erro do use case no schema Erro do contrato.
// Erros que não são *erro.Erro viram 500.
func responderErro(c *gin.Context, err error) {
	var e *erro.Erro
	if !errors.As(err, &e) {
		log.Printf("erro interno em %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, dto.ErroDTO{
			Codigo:   "ERRO_INTERNO",
			Mensagem: "Erro interno ao processar a requisição.",
		})
		return
	}

	resposta := dto.ErroDTO{Codigo: e.Codigo, Mensagem: e.Mensagem}
	for _, d := range e.Detalhes {
		resposta.Detalhes = append(resposta.Detalhes, dto.ErroDetalheDTO{Campo: d.Campo, Mensagem: d.Mensagem})
	}
	c.JSON(e.Status, resposta)
}

// lerJSON faz o bind do corpo; em caso de JSON malformado responde 400 e retorna false.
func lerJSON(c *gin.Context, destino any) bool {
	if err := c.ShouldBindJSON(destino); err != nil {
		responderErro(c, erro.RequisicaoInvalida("JSON_INVALIDO", "Corpo da requisição malformado: "+err.Error()))
		return false
	}
	return true
}

// campos acumula erros de validação dos campos do corpo (400).
type campos struct {
	detalhes []erro.Detalhe
}

func (v *campos) obrigatorio(nome string, presente bool) {
	if !presente {
		v.detalhes = append(v.detalhes, erro.Detalhe{Campo: nome, Mensagem: "obrigatório"})
	}
}

// data converte AAAA-MM-DD; retorna o zero se ausente ou inválida (registrando o erro).
func (v *campos) data(nome string, valor *string, obrigatoria bool) *time.Time {
	if valor == nil {
		if obrigatoria {
			v.obrigatorio(nome, false)
		}
		return nil
	}
	d, err := time.Parse("2006-01-02", *valor)
	if err != nil {
		v.detalhes = append(v.detalhes, erro.Detalhe{Campo: nome, Mensagem: "data inválida, use AAAA-MM-DD"})
		return nil
	}
	return &d
}

func (v *campos) erro() error {
	if len(v.detalhes) == 0 {
		return nil
	}
	return erro.RequisicaoInvalida("CAMPOS_INVALIDOS", "Há campos ausentes ou inválidos na requisição.", v.detalhes...)
}
