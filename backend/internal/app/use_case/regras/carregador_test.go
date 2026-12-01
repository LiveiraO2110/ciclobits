package regras_test

import (
	"errors"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"
)

func carregadorPadrao() (*regras.CarregadorCenario, *mocks.PedidoRepo, *mocks.OrdemRepo, *mocks.EstruturaRepo, *mocks.EstoqueRepo) {
	d := testutil.NovoCenarioPadrao()
	pedidos := &mocks.PedidoRepo{ListarFn: func() ([]model.Pedido, error) { return d.Pedidos, nil }}
	ordens := &mocks.OrdemRepo{ListarFn: func(repository.FiltroOrdens) ([]model.OrdemProducao, error) { return d.Ordens, nil }}
	estruturas := &mocks.EstruturaRepo{ListarFn: func() ([]model.EstruturaProduto, error) { return d.Estruturas, nil }}
	estoque := &mocks.EstoqueRepo{ListarFn: func() ([]model.Estoque, error) { return d.Estoque, nil }}
	return regras.NewCarregadorCenario(pedidos, ordens, estruturas, estoque), pedidos, ordens, estruturas, estoque
}

func TestCarregarCenario(t *testing.T) {
	t.Setenv("DATA_REFERENCIA", "2026-11-11")
	carregador, _, ordens, _, _ := carregadorPadrao()

	cen, err := carregador.Carregar()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !cen.Referencia.Equal(testutil.Referencia) {
		t.Fatalf("Referencia = %v, esperado a DATA_REFERENCIA", cen.Referencia)
	}
	// Carrega todas as ordens, sem filtro.
	if len(ordens.Filtros) != 1 || ordens.Filtros[0].Linha != "" || len(ordens.Filtros[0].Status) != 0 || ordens.Filtros[0].Pedido != "" {
		t.Fatalf("ordens deveriam ser listadas sem filtro, veio %+v", ordens.Filtros)
	}
	op1, ok := cen.Ordem("OP-0001")
	if !ok || !op1.Atrasada {
		t.Fatalf("OP-0001 deveria vir calculada como atrasada: %+v", op1)
	}
}

func TestCarregarCenarioPropagaErroDosRepositorios(t *testing.T) {
	falha := errors.New("falha no banco")
	casos := map[string]func(*mocks.PedidoRepo, *mocks.OrdemRepo, *mocks.EstruturaRepo, *mocks.EstoqueRepo){
		"pedidos": func(p *mocks.PedidoRepo, _ *mocks.OrdemRepo, _ *mocks.EstruturaRepo, _ *mocks.EstoqueRepo) {
			p.ListarFn = func() ([]model.Pedido, error) { return nil, falha }
		},
		"ordens": func(_ *mocks.PedidoRepo, o *mocks.OrdemRepo, _ *mocks.EstruturaRepo, _ *mocks.EstoqueRepo) {
			o.ListarFn = func(repository.FiltroOrdens) ([]model.OrdemProducao, error) { return nil, falha }
		},
		"estruturas": func(_ *mocks.PedidoRepo, _ *mocks.OrdemRepo, e *mocks.EstruturaRepo, _ *mocks.EstoqueRepo) {
			e.ListarFn = func() ([]model.EstruturaProduto, error) { return nil, falha }
		},
		"estoque": func(_ *mocks.PedidoRepo, _ *mocks.OrdemRepo, _ *mocks.EstruturaRepo, e *mocks.EstoqueRepo) {
			e.ListarFn = func() ([]model.Estoque, error) { return nil, falha }
		},
	}
	for nome, quebrar := range casos {
		t.Run(nome, func(t *testing.T) {
			carregador, p, o, es, est := carregadorPadrao()
			quebrar(p, o, es, est)
			cen, err := carregador.Carregar()
			if !errors.Is(err, falha) {
				t.Fatalf("esperava o erro do repositório, veio %v", err)
			}
			if cen != nil {
				t.Fatal("cenário deveria ser nil em caso de erro")
			}
		})
	}
}
