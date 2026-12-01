package mapper

import (
	"ciclobits/internal/app/dto"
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

func ToEstruturaProdutoDTO(e entity.EstruturaProdutoEntity) dto.EstruturaProdutoDTO {
	d := dto.EstruturaProdutoDTO{
		Produto:          ToProdutoDTO(e.Produto),
		TotalComponentes: len(e.Componentes),
		Componentes:      make([]dto.ComponenteDTO, 0, len(e.Componentes)),
	}
	for _, c := range e.Componentes {
		d.Componentes = append(d.Componentes, ToComponenteDTO(c))
	}
	return d
}

func ToComponenteDTO(c entity.ComponenteEntity) dto.ComponenteDTO {
	perda := 0.0
	if c.PerdaPercentual != nil {
		perda = *c.PerdaPercentual
	}
	// Vazio = uso exclusivo; no JSON sai [] e não null.
	tambemUsadoEm := c.TambemUsadoEm
	if tambemUsadoEm == nil {
		tambemUsadoEm = []string{}
	}
	return dto.ComponenteDTO{
		Material:        c.Material.Codigo,
		Descricao:       c.Material.Descricao,
		UnidadeMedida:   c.Material.UnidadeMedida,
		Quantidade:      c.Quantidade,
		PerdaPercentual: c.PerdaPercentual,
		TotalPara1Un:    arredondar(c.Quantidade * (1 + perda/100)),
		SaldoLivre:      c.SaldoLivre,
		TambemUsadoEm:   tambemUsadoEm,
	}
}
