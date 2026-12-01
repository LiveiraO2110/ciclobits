package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	PrioridadeAlta   = "alta"
	PrioridadeNormal = "normal"
	PrioridadeBaixa  = "baixa"
)

const (
	PedidoAceito     = "aceito" // criado, ainda sem ordem de produção vinculada
	PedidoPendente   = "pendente"
	PedidoEmProducao = "em_producao"
	PedidoAtendido   = "atendido"
	PedidoCancelado  = "cancelado"
)

type Pedido struct {
	Numero        string `gorm:"primaryKey"`
	Cliente       string
	ProdutoCodigo string
	Produto       Produto
	Quantidade    int16 `gorm:"check:chk_pedido_quantidade,quantidade >= 1"`
	DataPedido    time.Time
	DataEntrega   time.Time
	Prioridade    string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}
