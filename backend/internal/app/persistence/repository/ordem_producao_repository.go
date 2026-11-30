package repository

import (
	"ciclobits/internal/app/persistence/model"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrdemProducaoRepository struct {
	db *gorm.DB
}

func NewOrdemProducaoRepository(db *gorm.DB) *OrdemProducaoRepository {
	return &OrdemProducaoRepository{db: db}
}

// FiltroOrdens são os filtros opcionais de GET /ordens-producao.
type FiltroOrdens struct {
	Linha  string
	Status []string
	Pedido string
}

var statusAbertos = []string{
	model.OrdemProducaoPlanejada,
	model.OrdemProducaoLiberada,
	model.OrdemProducaoEmProducao,
}

func (r *OrdemProducaoRepository) comAssociacoes() *gorm.DB {
	return r.db.
		Preload("Produto").
		Preload("Pedido").
		Preload("LinhaProducao")
}

// Listar retorna as ordens filtradas, ordenadas por linha e sequência.
func (r *OrdemProducaoRepository) Listar(filtro FiltroOrdens) ([]model.OrdemProducao, error) {
	query := r.comAssociacoes()

	if filtro.Linha != "" {
		query = query.Where("linha_codigo = ?", filtro.Linha)
	}
	if len(filtro.Status) > 0 {
		query = query.Where("status IN ?", filtro.Status)
	}
	if filtro.Pedido != "" {
		query = query.Where("pedido_numero = ?", filtro.Pedido)
	}

	var ordens []model.OrdemProducao
	err := query.
		Order("linha_codigo ASC, sequencia_programacao ASC, numero ASC").
		Find(&ordens).Error
	return ordens, err
}

func (r *OrdemProducaoRepository) BuscarPorNumero(numero string) (model.OrdemProducao, error) {
	var ordem model.OrdemProducao
	err := r.comAssociacoes().
		Where("numero = ?", numero).
		First(&ordem).Error
	return ordem, err
}

// ExisteNumero considera também as ordens com soft delete, pois o número é a chave primária.
func (r *OrdemProducaoRepository) ExisteNumero(numero string) (bool, error) {
	var total int64
	err := r.db.Unscoped().
		Model(&model.OrdemProducao{}).
		Where("numero = ?", numero).
		Count(&total).Error
	return total > 0, err
}

// ProximoNumero gera o próximo número livre no formato OP-0000.
func (r *OrdemProducaoRepository) ProximoNumero() (string, error) {
	var numeros []string
	err := r.db.Unscoped().
		Model(&model.OrdemProducao{}).
		Where("numero LIKE ?", "OP-%").
		Pluck("numero", &numeros).Error
	if err != nil {
		return "", err
	}

	maior := 0
	for _, n := range numeros {
		if v, err := strconv.Atoi(strings.TrimPrefix(n, "OP-")); err == nil && v > maior {
			maior = v
		}
	}
	return fmt.Sprintf("OP-%04d", maior+1), nil
}

// ListarAbertasDaLinha retorna as ordens abertas (planejada, liberada, em_producao) da linha, por sequência.
func (r *OrdemProducaoRepository) ListarAbertasDaLinha(linha string) ([]model.OrdemProducao, error) {
	var ordens []model.OrdemProducao
	err := r.db.
		Where("linha_codigo = ? AND status IN ?", linha, statusAbertos).
		Order("sequencia_programacao ASC, numero ASC").
		Find(&ordens).Error
	return ordens, err
}

func (r *OrdemProducaoRepository) Criar(ordem model.OrdemProducao) error {
	return r.db.Omit(clause.Associations).Create(&ordem).Error
}

// SalvarVarias grava as ordens em uma única transação (usado ao reordenar a programação).
func (r *OrdemProducaoRepository) SalvarVarias(ordens []model.OrdemProducao) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for i := range ordens {
			ordem := semAssociacoes(ordens[i])
			if err := tx.Omit(clause.Associations).Save(&ordem).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// semAssociacoes zera as associações pré-carregadas para que só as FKs
// (linha_codigo, produto_codigo, pedido_numero) valham na gravação.
func semAssociacoes(o model.OrdemProducao) model.OrdemProducao {
	o.LinhaProducao = model.LinhaProducao{}
	o.Produto = model.Produto{}
	o.Pedido = nil
	return o
}
