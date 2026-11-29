package modules

import (
	"ciclobits/internal/app/persistence/repository"
	usecase "ciclobits/internal/app/use_case/ordem_producao"

	"gorm.io/gorm"
)

type OrdensProducao struct {
	Listar               *usecase.ListarOrdens
	Criar                *usecase.CriarOrdem
	Obter                *usecase.ObterOrdem
	Editar               *usecase.EditarOrdem
	ListarApontamentos   *usecase.ListarApontamentos
	RegistrarApontamento *usecase.RegistrarApontamento
}

func NewOrdensProducao(db *gorm.DB) *OrdensProducao {
	repo := repository.NewOrdemProducaoRepository(db)
	apontamentoRepo := repository.NewApontamentoRepository(db)
	pedidoRepo := repository.NewPedidoRepository(db)
	produtoRepo := repository.NewProdutoRepository(db)
	linhaRepo := repository.NewLinhaProducaoRepository(db)

	return &OrdensProducao{
		Listar:               usecase.NewListarOrdens(repo),
		Criar:                usecase.NewCriarOrdem(repo, pedidoRepo, produtoRepo, linhaRepo),
		Obter:                usecase.NewObterOrdem(repo),
		Editar:               usecase.NewEditarOrdem(repo, linhaRepo),
		ListarApontamentos:   usecase.NewListarApontamentos(apontamentoRepo, repo),
		RegistrarApontamento: usecase.NewRegistrarApontamento(apontamentoRepo, repo),
	}
}
