package usecase

import (
	"errors"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/use_case/regras"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"

	"gorm.io/gorm"
)

var errBanco = errors.New("falha no banco")

// cenarioFunc adapta uma função à interface carregadorCenario.
type cenarioFunc func() (*regras.Cenario, error)

func (f cenarioFunc) Carregar() (*regras.Cenario, error) { return f() }

// ambiente é um "banco" em memória atrás dos mocks: o repositório de pedidos grava
// na lista de pedidos do cenário, que é recalculado a cada Carregar.
//
// Cenário padrão (testutil.NovoCenarioPadrao, referência 2026-11-11):
//   - PV-001: pendente, 5 un, nada produzido, entrega 20/11, falta M001 (OP-0002).
//   - PV-002: em_producao, 8 un, 3 produzidas, entrega 15/11, atendível (OP-0001 atrasada).
//   - PV-003: atendido, 100 un, 100 produzidas, entrega 10/11 (OP-0004 concluída).
type ambiente struct {
	dados      testutil.DadosCenario
	produtos   map[string]model.Produto
	cenarioErr error

	repo        *mocks.PedidoGravacaoRepo
	produtoRepo *mocks.ProdutoRepo
}

func novoAmbiente() *ambiente {
	a := &ambiente{
		dados:    testutil.NovoCenarioPadrao(),
		produtos: map[string]model.Produto{"P001": testutil.ProdutoP001},
	}
	a.repo = &mocks.PedidoGravacaoRepo{
		ExisteNumeroFn: func(numero string) (bool, error) {
			for _, p := range a.dados.Pedidos {
				if p.Numero == numero {
					return true, nil
				}
			}
			return false, nil
		},
		ProximoNumeroFn: func() (string, error) { return "PED-0004", nil },
		CriarFn: func(p model.Pedido) error {
			p.Produto = a.produtos[p.ProdutoCodigo] // como o Preload("Produto") do repositório
			a.dados.Pedidos = append(a.dados.Pedidos, p)
			return nil
		},
	}
	a.produtoRepo = &mocks.ProdutoRepo{BuscarPorCodigoFn: func(codigo string) (model.Produto, error) {
		p, ok := a.produtos[codigo]
		if !ok {
			return model.Produto{}, gorm.ErrRecordNotFound
		}
		return p, nil
	}}
	return a
}

func (a *ambiente) cenario() carregadorCenario {
	return cenarioFunc(func() (*regras.Cenario, error) {
		if a.cenarioErr != nil {
			return nil, a.cenarioErr
		}
		d := a.dados
		return regras.MontarCenario(testutil.Referencia, d.Pedidos, d.Ordens, d.Estruturas, d.Estoque), nil
	})
}

func (a *ambiente) listar() *ListarPedidos { return NewListarPedidos(a.cenario()) }
func (a *ambiente) obter() *ObterPedido    { return NewObterPedido(a.cenario()) }
func (a *ambiente) criar() *CriarPedido {
	return NewCriarPedido(a.repo, a.produtoRepo, a.cenario())
}
