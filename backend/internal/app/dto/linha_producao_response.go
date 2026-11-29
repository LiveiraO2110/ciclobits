package dto

type LinhaProducaoDTO struct {
	Codigo          string `json:"codigo"`
	Nome            string `json:"nome"`
	Responsavel     string `json:"responsavel"`
	CapacidadeUnDia int16  `json:"capacidade_un_dia"`
}
