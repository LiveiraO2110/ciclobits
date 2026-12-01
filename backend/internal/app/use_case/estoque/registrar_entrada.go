package usecase

import (
	"ciclobits/internal/app/entity"
	"ciclobits/internal/app/erro"
	"ciclobits/internal/app/persistence/mapper"
	"ciclobits/internal/app/use_case/regras"
	"errors"

	"gorm.io/gorm"
)

// RegistrarEntradaEstoque registra a entrada de um material no estoque (POST /estoque/{material}/entrada).
type RegistrarEntradaEstoque struct {
	repo estoqueRepositorio
}

func NewRegistrarEntradaEstoque(
	repo estoqueRepositorio,
) *RegistrarEntradaEstoque {
	return &RegistrarEntradaEstoque{repo: repo}
}

// Registrar soma `quantidade` ao disponível do material e atualiza a data para a data de referência.
func (r *RegistrarEntradaEstoque) Registrar(material string, quantidade float64) (entity.EstoqueEntity, error) {
	if !(quantidade > 0) {
		return entity.EstoqueEntity{}, erro.RequisicaoInvalida(
			"QUANTIDADE_INVALIDA", "A quantidade da entrada deve ser maior que zero.",
			erro.Detalhe{Campo: "quantidade", Mensagem: "deve ser maior que zero"},
		)
	}

	estoque, err := r.repo.BuscarPorMaterial(material)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.EstoqueEntity{}, erro.NaoEncontrado(
			"MATERIAL_NAO_ENCONTRADO", "Material "+material+" não encontrado no estoque.",
		)
	}
	if err != nil {
		return entity.EstoqueEntity{}, err
	}

	estoque.QuantidadeDisponivel = regras.Arredondar(estoque.QuantidadeDisponivel + quantidade)
	estoque.DataAtualizacao = regras.DataReferencia()
	if err := r.repo.Salvar(estoque); err != nil {
		return entity.EstoqueEntity{}, err
	}
	return mapper.ToEstoqueEntity(estoque), nil
}
