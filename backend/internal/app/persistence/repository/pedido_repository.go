package repository

import (
	"ciclobits/internal/app/persistence/model"

	"gorm.io/gorm"
)

type PedidoRepository struct {
	db *gorm.DB
}

func NewPedidoRepository(db *gorm.DB) *PedidoRepository {
	return &PedidoRepository{db: db}
}

// Listar retorna todos os pedidos, com o produto, ordenados por data_entrega.
func (r *PedidoRepository) Listar() ([]model.Pedido, error) {
	var pedidos []model.Pedido
	err := r.db.
		Preload("Produto").
		Order("data_entrega ASC, numero ASC").
		Find(&pedidos).Error
	return pedidos, err
}

func (r *PedidoRepository) BuscarPorNumero(numero string) (model.Pedido, error) {
	var pedido model.Pedido
	err := r.db.
		Preload("Produto").
		Where("numero = ?", numero).
		First(&pedido).Error
	return pedido, err
}
