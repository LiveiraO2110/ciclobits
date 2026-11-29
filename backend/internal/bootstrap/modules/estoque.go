package modules

import (
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/estoque"

	"gorm.io/gorm"
)

type Estoque struct {
	Listar           *usecase.ListarEstoque
	RegistrarEntrada *usecase.RegistrarEntradaEstoque
}

func NewEstoque(db *gorm.DB) *Estoque {
	repo := repository.NewEstoqueRepository(db)
	materialRepo := repository.NewMaterialRepository(db)

	return &Estoque{
		Listar:           usecase.NewListarEstoque(repo),
		RegistrarEntrada: usecase.NewRegistrarEntradaEstoque(repo, materialRepo),
	}
}
