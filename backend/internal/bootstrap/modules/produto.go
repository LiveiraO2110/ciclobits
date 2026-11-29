package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/produto"

	"gorm.io/gorm"
)

type Produto struct {
	Controller *controller.ProdutoController
}

func NewProduto(db *gorm.DB) *Produto {
	repo := repository.NewProdutoRepository(db)
	listar := usecase.NewListarProdutos(repo)
	buscar_codigo := usecase.NewBuscarPorCodigo(repo)
	return &Produto{Controller: controller.NewProdutoController(listar, buscar_codigo)}
}
