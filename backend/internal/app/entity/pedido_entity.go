package entity

import "time"

type PedidoEntity struct {
	Numero      string
	Cliente     string
	Produto     ProdutoEntity
	Quantidade  int16
	DataPedido  time.Time
	DataEntrega time.Time
	Prioridade  string
	Status      string
}
