package dto

// OrdemProducaoDTO corresponde ao schema OrdemProducao. Os campos atrasada,
// dias_de_folga e aviso_material são calculados pelo use case (dependem da data
// de referência e do estoque) e chegam prontos na entity.
type OrdemProducaoDTO struct {
	Numero               string  `json:"numero"`
	Produto              string  `json:"produto"`
	ProdutoDescricao     string  `json:"produto_descricao"`
	Pedido               *string `json:"pedido"`
	Cliente              *string `json:"cliente"`
	DataEntregaPedido    *string `json:"data_entrega_pedido"`
	Prioridade           string  `json:"prioridade"`
	Linha                string  `json:"linha"`
	SequenciaProgramacao int16   `json:"sequencia_programacao"`
	QuantidadePlanejada  int16   `json:"quantidade_planejada"`
	QuantidadeProduzida  int16   `json:"quantidade_produzida"`
	QuantidadeRefugada   int16   `json:"quantidade_refugada"`
	DataEmissao          string  `json:"data_emissao"`
	DataInicioPrevista   string  `json:"data_inicio_prevista"`
	DataFimPrevista      string  `json:"data_fim_prevista"`
	DataConclusao        *string `json:"data_conclusao"`
	Status               string  `json:"status"`
	Observacao           *string `json:"observacao"`
	QuantidadeRestante   int16   `json:"quantidade_restante"`
	PercentualProduzido  int     `json:"percentual_produzido"`
	Atrasada             bool    `json:"atrasada"`
	DiasDeFolga          *int    `json:"dias_de_folga"`
	AvisoMaterial        *string `json:"aviso_material"`
}
