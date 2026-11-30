package repository

import (
	"ciclobits/internal/app/persistence/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ApontamentoRepository struct {
	db *gorm.DB
}

func NewApontamentoRepository(db *gorm.DB) *ApontamentoRepository {
	return &ApontamentoRepository{db: db}
}

// ListarPorOrdem retorna os apontamentos da ordem, do mais antigo ao mais recente.
func (r *ApontamentoRepository) ListarPorOrdem(numero string) ([]model.Apontamento, error) {
	var apontamentos []model.Apontamento
	err := r.db.
		Where("ordem_producao_numero = ?", numero).
		Order("data ASC, id ASC").
		Find(&apontamentos).Error
	return apontamentos, err
}

// RegistrarComOrdens grava o apontamento e as ordens alteradas (totais/status da ordem
// apontada e, se ela foi concluída, a nova sequência da linha) na mesma transação.
func (r *ApontamentoRepository) RegistrarComOrdens(apontamento model.Apontamento, ordens ...model.OrdemProducao) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Create(&apontamento).Error; err != nil {
			return err
		}
		for _, o := range ordens {
			o = semAssociacoes(o)
			if err := tx.Omit(clause.Associations).Save(&o).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
