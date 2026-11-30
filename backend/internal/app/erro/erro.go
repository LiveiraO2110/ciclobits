// Package erro define o erro de aplicação que segue o schema `Erro` do contrato
// (docs/openapi.yaml). Os use cases retornam *Erro e o controller usa o Status
// para escolher o código HTTP.
package erro

import "net/http"

type Detalhe struct {
	Campo    string
	Mensagem string
}

type Erro struct {
	Status   int
	Codigo   string
	Mensagem string
	Detalhes []Detalhe
}

func (e *Erro) Error() string {
	return e.Mensagem
}

func novo(status int, codigo, mensagem string, detalhes []Detalhe) *Erro {
	return &Erro{Status: status, Codigo: codigo, Mensagem: mensagem, Detalhes: detalhes}
}

// RequisicaoInvalida (400): requisição malformada ou valor fora do domínio.
func RequisicaoInvalida(codigo, mensagem string, detalhes ...Detalhe) *Erro {
	return novo(http.StatusBadRequest, codigo, mensagem, detalhes)
}

// NaoEncontrado (404).
func NaoEncontrado(codigo, mensagem string) *Erro {
	return novo(http.StatusNotFound, codigo, mensagem, nil)
}

// Conflito (409): conflito com o estado atual, ex.: número já existente.
func Conflito(codigo, mensagem string) *Erro {
	return novo(http.StatusConflict, codigo, mensagem, nil)
}

// RegraDeNegocio (422): requisição válida que viola uma regra de negócio.
func RegraDeNegocio(codigo, mensagem string, detalhes ...Detalhe) *Erro {
	return novo(http.StatusUnprocessableEntity, codigo, mensagem, detalhes)
}
