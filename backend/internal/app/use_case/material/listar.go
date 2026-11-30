package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	"errors"
)

// ListarMateriais lista os materiais (GET /materiais).
type ListarMateriais struct {
	repo *repository.MaterialRepository
}

func NewListarMateriais(
	repo *repository.MaterialRepository,
) *ListarMateriais {
	return &ListarMateriais{repo: repo}
}

func (l *ListarMateriais) Listar() (
	[]entity.MaterialEntity,
	error,
) {
	materiais := []entity.MaterialEntity{}

	materiaisModel, err := l.repo.Listar()

	if err != nil {
		return materiais, errors.New("Error ao buscar materiais")
	}

	for _, model := range materiaisModel {
		materiais = append(materiais, mapper.ToMaterialEntity(model))
	}

	return materiais, err
}
