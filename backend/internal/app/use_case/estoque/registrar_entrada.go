package usecase

import "ciclobits/internal/app/persistence/repository"

// RegistrarEntradaEstoque registra a entrada de um material no estoque (POST /estoque/{material}/entrada).
type RegistrarEntradaEstoque struct {
	repo         *repository.EstoqueRepository
	materialRepo *repository.MaterialRepository
}

func NewRegistrarEntradaEstoque(
	repo *repository.EstoqueRepository,
	materialRepo *repository.MaterialRepository,
) *RegistrarEntradaEstoque {
	return &RegistrarEntradaEstoque{repo: repo, materialRepo: materialRepo}
}
