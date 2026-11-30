package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
	"errors"

	"gorm.io/gorm"
)

// SimularProducao calcula o material necessário para uma quantidade e compara com o saldo livre, sem alterar dados (POST /produtos/{codigo}/simulacao).
type SimularProducao struct {
	produtoRepo   *repository.ProdutoRepository
	estruturaRepo *repository.EstruturaProdutoRepository
	estoqueRepo   *repository.EstoqueRepository
}

func NewSimularProducao(
	produtoRepo *repository.ProdutoRepository,
	estruturaRepo *repository.EstruturaProdutoRepository,
	estoqueRepo *repository.EstoqueRepository,
) *SimularProducao {
	return &SimularProducao{produtoRepo: produtoRepo, estruturaRepo: estruturaRepo, estoqueRepo: estoqueRepo}
}

func (s *SimularProducao) Simular(
	codigoProduto string,
	quantidade int,
) (
	entity.SimulacaoEntity,
	error,
) {
	if quantidade < 1 {
		return entity.SimulacaoEntity{}, erro.RequisicaoInvalida(
			"QUANTIDADE_INVALIDA", "A quantidade deve ser maior ou igual a 1.",
			erro.Detalhe{Campo: "quantidade", Mensagem: "mínimo 1"},
		)
	}

	produtoModel, err := s.produtoRepo.BuscarPorCodigo(codigoProduto)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.SimulacaoEntity{}, erro.NaoEncontrado("PRODUTO_NAO_ENCONTRADO", "Produto "+codigoProduto+" não encontrado.")
	}
	if err != nil {
		return entity.SimulacaoEntity{}, err
	}
	produto := mapper.ToProdutoEntity(produtoModel)

	// Produto sem estrutura cadastrada: não há material a consumir.
	var componentes []entity.ComponenteEntity
	estruturaModel, err := s.estruturaRepo.BuscarEstruturaPorCodigo(codigoProduto)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.SimulacaoEntity{}, err
	}
	if err == nil {
		componentes = mapper.ToEstruturaProdutoEntity(estruturaModel).Componentes
	}

	codigos := make([]string, 0, len(componentes))
	for _, c := range componentes {
		codigos = append(codigos, c.Material.Codigo)
	}
	estoqueModel, err := s.estoqueRepo.BuscarPorMateriais(codigos)
	if err != nil {
		return entity.SimulacaoEntity{}, err
	}
	estoques := map[string]entity.EstoqueEntity{}
	for _, m := range estoqueModel {
		e := mapper.ToEstoqueEntity(m)
		estoques[e.Material.Codigo] = e
	}

	simulacao := entity.SimulacaoEntity{
		Produto:          produto,
		Quantidade:       quantidade,
		AbaixoLoteMinimo: quantidade < int(produto.LoteMinimo),
		SemFaltas:        true,
		Componentes:      make([]entity.ComponenteSimuladoEntity, 0, len(componentes)),
	}

	for _, c := range componentes {
		estoque := estoques[c.Material.Codigo] // material sem estoque = saldo 0
		necessario := regras.Necessidade(float64(quantidade), c)
		saldoLivre := regras.SaldoLivre(estoque)
		situacao := regras.SituacaoMaterial(necessario, saldoLivre, estoque.EstoqueMinimo)

		if situacao == entity.SituacaoFalta {
			simulacao.SemFaltas = false
		}

		simulacao.Componentes = append(simulacao.Componentes, entity.ComponenteSimuladoEntity{
			Material:             c.Material,
			QuantidadePorUnidade: c.Quantidade,
			PerdaPercentual:      c.PerdaPercentual,
			Necessario:           necessario,
			SaldoLivre:           saldoLivre,
			Situacao:             situacao,
		})
	}

	return simulacao, nil
}
