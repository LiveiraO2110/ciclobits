package entity

type ProdutoEntity struct {
	Codigo             string
	Descricao          string
	UnidadeMedida      string
	LoteMinimo         int16
	Ativo              bool
	Roteiro            []RoteiroEntity
	LinhaProducao      *LinhaProducaoEntity
	Categoria          *string
	DescricaoDetalhada *string
}
