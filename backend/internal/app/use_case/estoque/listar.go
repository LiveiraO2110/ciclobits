package usecase

import "ciclobits/internal/app/persistence/repository"

// ListarEstoque lista o estoque dos materiais (GET /estoque).
type ListarEstoque struct {
	repo *repository.EstoqueRepository
}

func NewListarEstoque(
	repo *repository.EstoqueRepository,
) *ListarEstoque {
	return &ListarEstoque{repo: repo}
}
