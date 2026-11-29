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
