package modules

import (
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"

	"gorm.io/gorm"
)

// novoCarregadorCenario monta o carregador usado pelos cálculos que cruzam
// pedidos, ordens, estruturas e estoque (atrasos, folga, falta de material).
func novoCarregadorCenario(db *gorm.DB) *regras.CarregadorCenario {
	return regras.NewCarregadorCenario(
		repository.NewPedidoRepository(db),
		repository.NewOrdemProducaoRepository(db),
		repository.NewEstruturaProdutoRepository(db),
		repository.NewEstoqueRepository(db),
	)
}
