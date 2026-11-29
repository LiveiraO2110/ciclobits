package bootstrap

import (
	"ciclobits/internal/bootstrap/modules"

	"gorm.io/gorm"
)

type App struct {
	Estoque          *modules.Estoque
	Material         *modules.Material
	Pedido           *modules.Pedido
	Produto          *modules.Produto
	Recurso          *modules.Recurso
	OrdensProducao   *modules.OrdensProducao
	EstruturaProduto *modules.EstruturaProduto
	LinhaProducao    *modules.LinhaProducao
	Necessidade      *modules.Necessidade
	Dashboard        *modules.Dashboard
	Administracao    *modules.Administracao
}

func BuiltApp(db *gorm.DB) *App {

	estoque := modules.NewEstoque(db)
	material := modules.NewMaterial(db)
	pedido := modules.NewPedido(db)
	produto := modules.NewProduto(db)
	recurso := modules.NewRecurso(db)
	ordens_producao := modules.NewOrdensProducao(db)
	estrutura_produto := modules.NewEstruturaProduto(db)
	linha_producao := modules.NewLinhaProducao(db)
	necessidade := modules.NewNecessidade(db)
	dashboard := modules.NewDashboard(db)
	administracao := modules.NewAdministracao(db)

	return &App{
		Estoque:          estoque,
		Material:         material,
		Pedido:           pedido,
		Produto:          produto,
		Recurso:          recurso,
		OrdensProducao:   ordens_producao,
		EstruturaProduto: estrutura_produto,
		LinhaProducao:    linha_producao,
		Necessidade:      necessidade,
		Dashboard:        dashboard,
		Administracao:    administracao,
	}
}
