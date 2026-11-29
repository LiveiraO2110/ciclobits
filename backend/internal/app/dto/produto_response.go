package dto

type ProdutoDTO struct {
	Codigo             string       `json:"codigo"`
	Descricao          string       `json:"descricao"`
	UnidadeMedida      string       `json:"unidade_medida"`
	LoteMinimo         int16        `json:"lote_minimo"`
	Ativo              bool         `json:"ativo"`
	Roteiro            []RoteiroDTO `json:"roteiro"`
	Linha              *string      `json:"linha"`
	Categoria          *string      `json:"categoria"`
	DescricaoDetalhada *string      `json:"descricao_detalhada"`
	TempoTotalMin      float64      `json:"tempo_total_min"`
}
