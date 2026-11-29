package mapper

import (
	"ciclobits/internal/app/dto"
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/model"
)

func ToProdutoModel(p entity.ProdutoEntity) model.Produto {
	m := model.Produto{
		Codigo:             p.Codigo,
		Descricao:          p.Descricao,
		UnidadeMedida:      p.UnidadeMedida,
		LoteMinimo:         p.LoteMinimo,
		Ativo:              p.Ativo,
		LinhaCodigo:        linhaCodigoOpcional(p.LinhaProducao),
		Categoria:          p.Categoria,
		DescricaoDetalhada: p.DescricaoDetalhada,
	}

	for _, etapa := range p.Roteiro {
		r := ToRoteiroModel(etapa)
		r.ProdutoCodigo = p.Codigo
		m.Roteiro = append(m.Roteiro, r)
	}

	return m
}

func ToProdutoEntity(m model.Produto) entity.ProdutoEntity {
	p := entity.ProdutoEntity{
		Codigo:             m.Codigo,
		Descricao:          m.Descricao,
		UnidadeMedida:      m.UnidadeMedida,
		LoteMinimo:         m.LoteMinimo,
		Ativo:              m.Ativo,
		LinhaProducao:      linhaEntityOpcional(m.LinhaCodigo, m.LinhaProducao),
		Categoria:          m.Categoria,
		DescricaoDetalhada: m.DescricaoDetalhada,
	}

	for _, etapa := range m.Roteiro {
		p.Roteiro = append(p.Roteiro, ToRoteiroEntity(etapa))
	}

	return p
}

func ToProdutoDTO(p entity.ProdutoEntity) dto.ProdutoDTO {
	d := dto.ProdutoDTO{
		Codigo:             p.Codigo,
		Descricao:          p.Descricao,
		UnidadeMedida:      p.UnidadeMedida,
		LoteMinimo:         p.LoteMinimo,
		Ativo:              p.Ativo,
		Roteiro:            make([]dto.RoteiroDTO, 0, len(p.Roteiro)),
		Categoria:          p.Categoria,
		DescricaoDetalhada: p.DescricaoDetalhada,
	}

	if p.LinhaProducao != nil {
		d.Linha = &p.LinhaProducao.Codigo
	}

	for _, roteiro := range p.Roteiro {
		d.Roteiro = append(d.Roteiro, ToRoteiroDTO(roteiro))
		d.TempoTotalMin += roteiro.TempoUnitarioMin
	}

	return d
}

func produtoEntityDaFK(codigo string, m model.Produto) entity.ProdutoEntity {
	if m.Codigo != "" {
		return ToProdutoEntity(m)
	}
	return entity.ProdutoEntity{Codigo: codigo}
}
