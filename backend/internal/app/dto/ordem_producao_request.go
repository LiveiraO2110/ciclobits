package dto

// OrdemEntradaRequest é o corpo de POST /ordens-producao (schema OrdemEntrada).
// Ponteiros distinguem campo ausente de valor zero.
type OrdemEntradaRequest struct {
	Numero              *string `json:"numero"`
	Produto             *string `json:"produto"`
	Pedido              *string `json:"pedido"`
	QuantidadePlanejada *int    `json:"quantidade_planejada"`
	Linha               *string `json:"linha"`
	Prioridade          *string `json:"prioridade"`
	DataInicioPrevista  *string `json:"data_inicio_prevista"`
	DataFimPrevista     *string `json:"data_fim_prevista"`
	Observacao          *string `json:"observacao"`
}

// ApontamentoEntradaRequest é o corpo de POST /ordens-producao/{numero}/apontamentos.
type ApontamentoEntradaRequest struct {
	Data                *string `json:"data"`
	QuantidadeProduzida *int    `json:"quantidade_produzida"`
	QuantidadeRefugada  *int    `json:"quantidade_refugada"`
}
