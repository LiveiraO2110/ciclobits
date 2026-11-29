package usecase

import "ciclobits/internal/app/persistence/repository"

// ListarMateriais lista os materiais (GET /materiais).
type ListarMateriais struct {
	repo *repository.MaterialRepository
}

func NewListarMateriais(
	repo *repository.MaterialRepository,
) *ListarMateriais {
	return &ListarMateriais{repo: repo}
}
