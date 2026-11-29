package dto

type MaterialDTO struct {
	Codigo             string `json:"codigo"`
	Descricao          string `json:"descricao"`
	Tipo               string `json:"tipo"`
	UnidadeMedida      string `json:"unidade_medida"`
	PrazoReposicaoDias *int16 `json:"prazo_reposicao_dias"`
}
