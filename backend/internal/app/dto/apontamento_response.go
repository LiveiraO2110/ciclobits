package dto

type ApontamentoDTO struct {
	ID                  uint   `json:"id"`
	Ordem               string `json:"ordem"`
	Data                string `json:"data"`
	QuantidadeProduzida int16  `json:"quantidade_produzida"`
	QuantidadeRefugada  int16  `json:"quantidade_refugada"`
}
