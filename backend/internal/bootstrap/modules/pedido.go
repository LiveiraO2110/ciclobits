package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/pedido"

	"gorm.io/gorm"
)

type Pedido struct {
	Controller *controller.PedidoController
}

func NewPedido(db *gorm.DB) *Pedido {
	repo := repository.NewPedidoRepository(db)
	produtoRepo := repository.NewProdutoRepository(db)

	return &Pedido{
		Controller: controller.NewPedidoController(
			usecase.NewListarPedidos(repo),
			usecase.NewCriarPedido(repo, produtoRepo),
			usecase.NewObterPedido(repo),
		),
	}
}
