package modules

import (
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/pedido"

	"gorm.io/gorm"
)

type Pedido struct {
	Listar *usecase.ListarPedidos
	Criar  *usecase.CriarPedido
	Obter  *usecase.ObterPedido
}

func NewPedido(db *gorm.DB) *Pedido {
	repo := repository.NewPedidoRepository(db)
	produtoRepo := repository.NewProdutoRepository(db)

	return &Pedido{
		Listar: usecase.NewListarPedidos(repo),
		Criar:  usecase.NewCriarPedido(repo, produtoRepo),
		Obter:  usecase.NewObterPedido(repo),
	}
}
