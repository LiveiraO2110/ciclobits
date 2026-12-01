package usecase

import (
	"errors"
	"sort"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"

	"gorm.io/gorm"
)

var errBanco = errors.New("falha no banco")

// cenarioFunc adapta uma função à interface carregadorCenario.
type cenarioFunc func() (*regras.Cenario, error)

func (f cenarioFunc) Carregar() (*regras.Cenario, error) { return f() }

// ambiente é um "banco" em memória atrás dos mocks: os repositórios mockados leem e
// gravam no mapa de ordens, e o cenário é recalculado a cada Carregar a partir dele,
// como acontece em produção após uma gravação.
type ambiente struct {
	dados        testutil.DadosCenario
	ordens       map[string]model.OrdemProducao
	produtos     map[string]model.Produto
	linhas       map[string]model.LinhaProducao
	pedidos      map[string]model.Pedido
	apontamentos []model.Apontamento

	ordemRepo       *mocks.OrdemRepo
	apontamentoRepo *mocks.ApontamentoRepo
	pedidoRepo      *mocks.PedidoRepo
	produtoRepo     *mocks.ProdutoRepo
	linhaRepo       *mocks.LinhaRepo
	cenarioErr      error
	consultasLinha  []string // linhas passadas a ListarAbertasDaLinha
}

func novoAmbiente() *ambiente {
	a := &ambiente{
		dados:    testutil.NovoCenarioPadrao(),
		ordens:   map[string]model.OrdemProducao{},
		produtos: map[string]model.Produto{"P001": testutil.ProdutoP001},
		linhas:   map[string]model.LinhaProducao{"L1": testutil.LinhaL1, "L2": testutil.LinhaL2},
		pedidos:  map[string]model.Pedido{},
	}
	for _, o := range a.dados.Ordens {
		a.ordens[o.Numero] = o
	}
	for _, p := range a.dados.Pedidos {
		a.pedidos[p.Numero] = p
	}

	a.ordemRepo = &mocks.OrdemRepo{
		ListarFn: func(f repository.FiltroOrdens) ([]model.OrdemProducao, error) {
			var r []model.OrdemProducao
			for _, o := range a.listaOrdens() {
				if f.Linha != "" && o.LinhaCodigo != f.Linha {
					continue
				}
				if f.Pedido != "" && (o.PedidoNumero == nil || *o.PedidoNumero != f.Pedido) {
					continue
				}
				if len(f.Status) > 0 && !contem(f.Status, o.Status) {
					continue
				}
				r = append(r, o)
			}
			return r, nil
		},
		BuscarPorNumeroFn: func(numero string) (model.OrdemProducao, error) {
			o, ok := a.ordens[numero]
			if !ok {
				return model.OrdemProducao{}, gorm.ErrRecordNotFound
			}
			return a.comAssociacoes(o), nil
		},
		ExisteNumeroFn: func(numero string) (bool, error) {
			_, ok := a.ordens[numero]
			return ok, nil
		},
		ProximoNumeroFn: func() (string, error) { return "OP-0005", nil },
		ListarAbertasDaLinhaFn: func(linha string) ([]model.OrdemProducao, error) {
			a.consultasLinha = append(a.consultasLinha, linha)
			var r []model.OrdemProducao
			for _, o := range a.listaOrdens() {
				if o.LinhaCodigo == linha && regras.OrdemAberta(o.Status) {
					r = append(r, o)
				}
			}
			sort.SliceStable(r, func(i, j int) bool { return r[i].SequenciaProgramacao < r[j].SequenciaProgramacao })
			return r, nil
		},
		CriarFn: func(o model.OrdemProducao) error {
			a.ordens[o.Numero] = o
			return nil
		},
		SalvarVariasFn: func(os []model.OrdemProducao) error {
			for _, o := range os {
				a.ordens[o.Numero] = o
			}
			return nil
		},
	}
	a.apontamentoRepo = &mocks.ApontamentoRepo{
		ListarPorOrdemFn: func(numero string) ([]model.Apontamento, error) {
			var r []model.Apontamento
			for _, ap := range a.apontamentos {
				if ap.OrdemProducaoNumero == numero {
					r = append(r, ap)
				}
			}
			return r, nil
		},
		RegistrarComOrdensFn: func(ap model.Apontamento, os ...model.OrdemProducao) error {
			a.apontamentos = append(a.apontamentos, ap)
			for _, o := range os {
				a.ordens[o.Numero] = o
			}
			return nil
		},
	}
	a.pedidoRepo = &mocks.PedidoRepo{
		BuscarPorNumeroFn: func(numero string) (model.Pedido, error) {
			p, ok := a.pedidos[numero]
			if !ok {
				return model.Pedido{}, gorm.ErrRecordNotFound
			}
			return p, nil
		},
		AtualizarStatusFn: func(numero, status string) error {
			p := a.pedidos[numero]
			p.Status = status
			a.pedidos[numero] = p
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
	a.linhaRepo = &mocks.LinhaRepo{BuscarPorCodigoFn: func(codigo string) (model.LinhaProducao, error) {
		l, ok := a.linhas[codigo]
		if !ok {
			return model.LinhaProducao{}, gorm.ErrRecordNotFound
		}
		return l, nil
	}}
	return a
}

// cenario recalcula o cenário a partir do estado atual das ordens.
func (a *ambiente) cenario() carregadorCenario {
	return cenarioFunc(func() (*regras.Cenario, error) {
		if a.cenarioErr != nil {
			return nil, a.cenarioErr
		}
		return regras.MontarCenario(testutil.Referencia, a.dados.Pedidos, a.listaOrdens(), a.dados.Estruturas, a.dados.Estoque), nil
	})
}

// listaOrdens devolve as ordens ordenadas por número, com as associações "pré-carregadas".
func (a *ambiente) listaOrdens() []model.OrdemProducao {
	r := make([]model.OrdemProducao, 0, len(a.ordens))
	for _, o := range a.ordens {
		r = append(r, a.comAssociacoes(o))
	}
	sort.Slice(r, func(i, j int) bool { return r[i].Numero < r[j].Numero })
	return r
}

func (a *ambiente) comAssociacoes(o model.OrdemProducao) model.OrdemProducao {
	o.LinhaProducao = a.linhas[o.LinhaCodigo]
	o.Produto = a.produtos[o.ProdutoCodigo]
	o.Pedido = nil
	if o.PedidoNumero != nil {
		if p, ok := a.pedidos[*o.PedidoNumero]; ok {
			o.Pedido = &p
		}
	}
	return o
}

func (a *ambiente) criar() *CriarOrdem {
	return NewCriarOrdem(a.ordemRepo, a.pedidoRepo, a.produtoRepo, a.linhaRepo, a.cenario())
}

func (a *ambiente) editar() *EditarOrdem {
	return NewEditarOrdem(a.ordemRepo, a.linhaRepo, a.cenario())
}

func (a *ambiente) listar() *ListarOrdens {
	return NewListarOrdens(a.ordemRepo, a.cenario())
}

func (a *ambiente) obter() *ObterOrdem {
	return NewObterOrdem(a.ordemRepo, a.cenario())
}

func (a *ambiente) listarApontamentos() *ListarApontamentos {
	return NewListarApontamentos(a.apontamentoRepo, a.ordemRepo)
}

func (a *ambiente) registrar() *RegistrarApontamento {
	return NewRegistrarApontamento(a.apontamentoRepo, a.ordemRepo, a.pedidoRepo, a.cenario())
}

// sequencias devolve numero → sequência das ordens gravadas no "banco".
func (a *ambiente) sequencias(numeros ...string) map[string]int16 {
	r := map[string]int16{}
	for _, n := range numeros {
		r[n] = a.ordens[n].SequenciaProgramacao
	}
	return r
}

func contem(lista []string, v string) bool {
	for _, s := range lista {
		if s == v {
			return true
		}
	}
	return false
}
