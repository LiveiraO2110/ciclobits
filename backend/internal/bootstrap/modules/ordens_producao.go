package modules

import (
	"ciclobits/internal/app/controller"
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/ordem_producao"

	"gorm.io/gorm"
)

type OrdensProducao struct {
	Controller *controller.OrdemProducaoController
}

func NewOrdensProducao(db *gorm.DB) *OrdensProducao {
	repo := repository.NewOrdemProducaoRepository(db)
	apontamentoRepo := repository.NewApontamentoRepository(db)
	pedidoRepo := repository.NewPedidoRepository(db)
	produtoRepo := repository.NewProdutoRepository(db)
	linhaRepo := repository.NewLinhaProducaoRepository(db)
	cenario := novoCarregadorCenario(db)

	return &OrdensProducao{
		Controller: controller.NewOrdemProducaoController(
			usecase.NewListarOrdens(repo, cenario),
			usecase.NewCriarOrdem(repo, pedidoRepo, produtoRepo, linhaRepo, cenario),
			usecase.NewObterOrdem(repo, cenario),
			usecase.NewEditarOrdem(repo, linhaRepo, cenario),
			usecase.NewListarApontamentos(apontamentoRepo, repo),
			usecase.NewRegistrarApontamento(apontamentoRepo, repo, pedidoRepo, cenario),
		),
	}
}
