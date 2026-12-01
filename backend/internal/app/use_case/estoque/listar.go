package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
)

// ListarEstoque lista o estoque dos materiais (GET /estoque).
type ListarEstoque struct {
	repo estoqueRepositorio
}

func NewListarEstoque(
	repo estoqueRepositorio,
) *ListarEstoque {
	return &ListarEstoque{repo: repo}
}

func (l *ListarEstoque) Listar() ([]entity.EstoqueEntity, error) {
	modelos, err := l.repo.Listar()
	if err != nil {
		return nil, err
	}

	itens := make([]entity.EstoqueEntity, 0, len(modelos))
	for _, m := range modelos {
		itens = append(itens, mapper.ToEstoqueEntity(m))
	}
	return itens, nil
}
