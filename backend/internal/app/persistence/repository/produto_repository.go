package repository

import (
	"ciclobits/internal/app/persistence/model"

	"gorm.io/gorm"
)

type ProdutoRepository struct {
	db *gorm.DB
}

func NewProdutoRepository(db *gorm.DB) *ProdutoRepository {
	return &ProdutoRepository{db: db}
}

func (r *ProdutoRepository) Salvar(
	produto model.Produto,
) error {
	return r.db.Create(produto).Error
}

// FiltroProdutos são os filtros opcionais de GET /produtos (?ativo=&linha=).
type FiltroProdutos struct {
	Ativo *bool
	Linha string
}

func (r *ProdutoRepository) Listar(filtro FiltroProdutos) (
	[]model.Produto,
	error,
) {
	var produtos []model.Produto

	consulta := r.db.
		Preload("Roteiro", func(db *gorm.DB) *gorm.DB {
			return db.Order("sequencia ASC")
		})
	if filtro.Ativo != nil {
		consulta = consulta.Where("ativo = ?", *filtro.Ativo)
	}
	if filtro.Linha != "" {
		consulta = consulta.Where("linha_codigo = ?", filtro.Linha)
	}

	err := consulta.Order("codigo ASC").Find(&produtos).Error

	return produtos, err
}

func (r *ProdutoRepository) BuscarPorCodigo(codigo string) (
	model.Produto,
	error,
) {
	var produto model.Produto

	err := r.db.
		Preload("Roteiro", func(db *gorm.DB) *gorm.DB {
			return db.Order("sequencia ASC")
		}).
		Where("codigo = ?", codigo).
		First(&produto).Error

	if err != nil {
		return model.Produto{}, err
	}

	return produto, nil
}
