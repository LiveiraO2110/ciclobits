package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/use_case/regras"
	"errors"
	"sort"

	"gorm.io/gorm"
)

// ObterEstruturaProduto retorna a estrutura (BOM) de um produto (GET /produtos/{codigo}/estrutura),
// com o saldo livre de cada material e os outros produtos que também o usam.
type ObterEstruturaProduto struct {
	produtoRepo   produtoBuscador
	estruturaRepo estruturaRepositorio
	estoqueRepo   estoqueBuscador
}

func NewObterEstruturaProduto(
	produtoRepo produtoBuscador,
	estruturaRepo estruturaRepositorio,
	estoqueRepo estoqueBuscador,
) *ObterEstruturaProduto {
	return &ObterEstruturaProduto{produtoRepo: produtoRepo, estruturaRepo: estruturaRepo, estoqueRepo: estoqueRepo}
}

func (s *ObterEstruturaProduto) ObterEstrturaProduto(codigo string) (
	entity.EstruturaProdutoEntity,
	error,
) {
	if codigo == "" {
		return entity.EstruturaProdutoEntity{}, erro.RequisicaoInvalida("CODIGO_OBRIGATORIO", "O código do produto é obrigatório.")
	}

	produtoModel, err := s.produtoRepo.BuscarPorCodigo(codigo)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.EstruturaProdutoEntity{}, produtoNaoEncontrado(codigo)
	}
	if err != nil {
		return entity.EstruturaProdutoEntity{}, err
	}

	// Produto sem estrutura cadastrada: responde com a lista de componentes vazia.
	estrutura := entity.EstruturaProdutoEntity{Produto: mapper.ToProdutoEntity(produtoModel)}
	estruturaModel, err := s.estruturaRepo.BuscarEstruturaPorCodigo(codigo)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return estrutura, nil
	}
	if err != nil {
		return entity.EstruturaProdutoEntity{}, err
	}
	estrutura.ID = estruturaModel.ID
	estrutura.Componentes = mapper.ToEstruturaProdutoEntity(estruturaModel).Componentes

	if err := s.completarComponentes(codigo, estrutura.Componentes); err != nil {
		return entity.EstruturaProdutoEntity{}, err
	}
	return estrutura, nil
}

// completarComponentes preenche saldo_livre e tambem_usado_em de cada componente.
func (s *ObterEstruturaProduto) completarComponentes(produto string, componentes []entity.ComponenteEntity) error {
	codigos := make([]string, 0, len(componentes))
	for _, c := range componentes {
		codigos = append(codigos, c.Material.Codigo)
	}

	estoqueModel, err := s.estoqueRepo.BuscarPorMateriais(codigos)
	if err != nil {
		return err
	}
	saldos := map[string]float64{}
	for _, m := range estoqueModel {
		e := mapper.ToEstoqueEntity(m)
		saldos[e.Material.Codigo] = regras.SaldoLivre(e)
	}

	estruturas, err := s.estruturaRepo.Listar()
	if err != nil {
		return err
	}
	usadoEm := map[string][]string{}
	for _, e := range estruturas {
		if e.ProdutoCodigo == produto {
			continue
		}
		for _, c := range e.Componentes {
			usadoEm[c.MaterialCodigo] = append(usadoEm[c.MaterialCodigo], e.ProdutoCodigo)
		}
	}

	for i := range componentes {
		material := componentes[i].Material.Codigo
		outros := append([]string{}, usadoEm[material]...)
		sort.Strings(outros)
		componentes[i].SaldoLivre = saldos[material]
		componentes[i].TambemUsadoEm = outros
	}
	return nil
}
