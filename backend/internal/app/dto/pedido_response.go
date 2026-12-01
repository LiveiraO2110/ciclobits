package dto

// PedidoDTO corresponde à parte persistida do schema PedidoDetalhe. Os campos
// calculados (quantidade_produzida, quantidade_a_produzir, dias_para_entrega,
// materiais, ordens) dependem das ordens e da data de referência.
type PedidoDTO struct {
	Numero           string `json:"numero"`
	Cliente          string `json:"cliente"`
	Produto          string `json:"produto"`
	ProdutoDescricao string `json:"produto_descricao"`
	Quantidade       int16  `json:"quantidade"`
	DataPedido       string `json:"data_pedido"`
	DataEntrega      string `json:"data_entrega"`
	Prioridade       string `json:"prioridade"`
	Status           string `json:"status"`
}

// ResumoOrdemDTO corresponde ao schema ResumoOrdem.
type ResumoOrdemDTO struct {
	Numero   string `json:"numero"`
	Status   string `json:"status"`
	Atrasada bool   `json:"atrasada"`
}

// PedidoDetalheDTO corresponde ao schema PedidoDetalhe completo: a parte
// persistida (PedidoDTO, achatada no JSON) mais os campos calculados.
// `materiais` é omitido para pedidos atendidos ou cancelados.
type PedidoDetalheDTO struct {
	PedidoDTO
	QuantidadeProduzida int              `json:"quantidade_produzida"`
	QuantidadeAProduzir int              `json:"quantidade_a_produzir"`
	DiasParaEntrega     int              `json:"dias_para_entrega"`
	Materiais           *string          `json:"materiais,omitempty"`
	Ordens              []ResumoOrdemDTO `json:"ordens"`
}
