package repository

import (
	"ciclobits/internal/app/persistence/model"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

// ExisteNumero considera também os pedidos com soft delete, pois o número é a chave primária.
func (r *PedidoRepository) ExisteNumero(numero string) (bool, error) {
	var total int64
	err := r.db.Unscoped().
		Model(&model.Pedido{}).
		Where("numero = ?", numero).
		Count(&total).Error
	return total > 0, err
}

// ProximoNumero gera o próximo número livre no formato PED-0000.
func (r *PedidoRepository) ProximoNumero() (string, error) {
	var numeros []string
	err := r.db.Unscoped().
		Model(&model.Pedido{}).
		Where("numero LIKE ?", "PED-%").
		Pluck("numero", &numeros).Error
	if err != nil {
		return "", err
	}

	maior := 0
	for _, n := range numeros {
		if v, err := strconv.Atoi(strings.TrimPrefix(n, "PED-")); err == nil && v > maior {
			maior = v
		}
	}
	return fmt.Sprintf("PED-%04d", maior+1), nil
}

// AtualizarStatus grava o novo status do pedido.
func (r *PedidoRepository) AtualizarStatus(numero, status string) error {
	return r.db.Model(&model.Pedido{}).Where("numero = ?", numero).Update("status", status).Error
}

func (r *PedidoRepository) Criar(pedido model.Pedido) error {
	return r.db.Omit(clause.Associations).Create(&pedido).Error
}
