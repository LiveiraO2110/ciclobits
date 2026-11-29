package mapper

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToEstruturaProdutoModel(e entity.EstruturaProdutoEntity) model.EstruturaProduto {
	m := model.EstruturaProduto{
		ID:            e.ID,
		ProdutoCodigo: e.Produto.Codigo,
	}
	for _, c := range e.Componentes {
		comp := ToComponenteModel(c)
		comp.EstruturaProdutoID = e.ID
		m.Componentes = append(m.Componentes, comp)
	}
	return m
}

func ToEstruturaProdutoEntity(m model.EstruturaProduto) entity.EstruturaProdutoEntity {
	e := entity.EstruturaProdutoEntity{
		ID:      m.ID,
		Produto: produtoEntityDaFK(m.ProdutoCodigo, m.Produto),
	}
	for _, c := range m.Componentes {
		e.Componentes = append(e.Componentes, ToComponenteEntity(c))
	}
	return e
}

func ToComponenteModel(c entity.ComponenteEntity) model.Componente {
	return model.Componente{
		ID:              c.ID,
		MaterialCodigo:  c.Material.Codigo,
		Quantidade:      c.Quantidade,
		PerdaPercentual: c.PerdaPercentual,
	}
}

func ToComponenteEntity(m model.Componente) entity.ComponenteEntity {
	return entity.ComponenteEntity{
		ID:              m.ID,
		Material:        materialEntityDaFK(m.MaterialCodigo, m.Material),
		Quantidade:      m.Quantidade,
		PerdaPercentual: m.PerdaPercentual,
	}
}
