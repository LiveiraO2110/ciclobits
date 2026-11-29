package entity

type MaterialEntity struct {
	Codigo             string
	Descricao          string
	Tipo               string
	UnidadeMedida      string
	PrazoReposicaoDias *int16
}
