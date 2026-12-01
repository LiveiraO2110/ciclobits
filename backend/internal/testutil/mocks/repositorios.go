// Package mocks reúne dublês escritos à mão para os testes unitários.
// Cada mock expõe campos-função (XxxFn): se o campo for nil, o método devolve
// valores zero e nenhum erro. Os mocks também registram as chamadas recebidas
// para que os testes possam verificar o que foi gravado.
package mocks

import (
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/app/use_case/regras"
)

// --- Produto --- //

type ProdutoRepo struct {
	ListarFn          func(filtro repository.FiltroProdutos) ([]model.Produto, error)
	BuscarPorCodigoFn func(codigo string) (model.Produto, error)
}

func (m *ProdutoRepo) Listar(filtro repository.FiltroProdutos) ([]model.Produto, error) {
	if m.ListarFn == nil {
		return nil, nil
	}
	return m.ListarFn(filtro)
}

func (m *ProdutoRepo) BuscarPorCodigo(codigo string) (model.Produto, error) {
	if m.BuscarPorCodigoFn == nil {
		return model.Produto{}, nil
	}
	return m.BuscarPorCodigoFn(codigo)
}

// --- Estrutura do produto --- //

type EstruturaRepo struct {
	ListarFn                   func() ([]model.EstruturaProduto, error)
	BuscarEstruturaPorCodigoFn func(codigo string) (model.EstruturaProduto, error)
}

func (m *EstruturaRepo) Listar() ([]model.EstruturaProduto, error) {
	if m.ListarFn == nil {
		return nil, nil
	}
	return m.ListarFn()
}

func (m *EstruturaRepo) BuscarEstruturaPorCodigo(codigo string) (model.EstruturaProduto, error) {
	if m.BuscarEstruturaPorCodigoFn == nil {
		return model.EstruturaProduto{}, nil
	}
	return m.BuscarEstruturaPorCodigoFn(codigo)
}

// --- Estoque --- //

type EstoqueRepo struct {
	ListarFn             func() ([]model.Estoque, error)
	BuscarPorMateriaisFn func(codigos []string) ([]model.Estoque, error)
}

func (m *EstoqueRepo) Listar() ([]model.Estoque, error) {
	if m.ListarFn == nil {
		return nil, nil
	}
	return m.ListarFn()
}

func (m *EstoqueRepo) BuscarPorMateriais(codigos []string) ([]model.Estoque, error) {
	if m.BuscarPorMateriaisFn == nil {
		return nil, nil
	}
	return m.BuscarPorMateriaisFn(codigos)
}

// --- Pedido --- //

type PedidoRepo struct {
	ListarFn          func() ([]model.Pedido, error)
	BuscarPorNumeroFn func(numero string) (model.Pedido, error)
	AtualizarStatusFn func(numero, status string) error
}

func (m *PedidoRepo) AtualizarStatus(numero, status string) error {
	if m.AtualizarStatusFn == nil {
		return nil
	}
	return m.AtualizarStatusFn(numero, status)
}

func (m *PedidoRepo) Listar() ([]model.Pedido, error) {
	if m.ListarFn == nil {
		return nil, nil
	}
	return m.ListarFn()
}

func (m *PedidoRepo) BuscarPorNumero(numero string) (model.Pedido, error) {
	if m.BuscarPorNumeroFn == nil {
		return model.Pedido{}, nil
	}
	return m.BuscarPorNumeroFn(numero)
}

// --- Ordem de produção --- //

type OrdemRepo struct {
	ListarFn               func(filtro repository.FiltroOrdens) ([]model.OrdemProducao, error)
	BuscarPorNumeroFn      func(numero string) (model.OrdemProducao, error)
	ExisteNumeroFn         func(numero string) (bool, error)
	ProximoNumeroFn        func() (string, error)
	ListarAbertasDaLinhaFn func(linha string) ([]model.OrdemProducao, error)
	CriarFn                func(ordem model.OrdemProducao) error
	SalvarVariasFn         func(ordens []model.OrdemProducao) error

	// Registro das chamadas de escrita.
	Criadas []model.OrdemProducao
	Salvas  [][]model.OrdemProducao
	Filtros []repository.FiltroOrdens
}

func (m *OrdemRepo) Listar(filtro repository.FiltroOrdens) ([]model.OrdemProducao, error) {
	m.Filtros = append(m.Filtros, filtro)
	if m.ListarFn == nil {
		return nil, nil
	}
	return m.ListarFn(filtro)
}

func (m *OrdemRepo) BuscarPorNumero(numero string) (model.OrdemProducao, error) {
	if m.BuscarPorNumeroFn == nil {
		return model.OrdemProducao{}, nil
	}
	return m.BuscarPorNumeroFn(numero)
}

func (m *OrdemRepo) ExisteNumero(numero string) (bool, error) {
	if m.ExisteNumeroFn == nil {
		return false, nil
	}
	return m.ExisteNumeroFn(numero)
}

func (m *OrdemRepo) ProximoNumero() (string, error) {
	if m.ProximoNumeroFn == nil {
		return "", nil
	}
	return m.ProximoNumeroFn()
}

func (m *OrdemRepo) ListarAbertasDaLinha(linha string) ([]model.OrdemProducao, error) {
	if m.ListarAbertasDaLinhaFn == nil {
		return nil, nil
	}
	return m.ListarAbertasDaLinhaFn(linha)
}

func (m *OrdemRepo) Criar(ordem model.OrdemProducao) error {
	m.Criadas = append(m.Criadas, ordem)
	if m.CriarFn == nil {
		return nil
	}
	return m.CriarFn(ordem)
}

func (m *OrdemRepo) SalvarVarias(ordens []model.OrdemProducao) error {
	m.Salvas = append(m.Salvas, ordens)
	if m.SalvarVariasFn == nil {
		return nil
	}
	return m.SalvarVariasFn(ordens)
}

// --- Apontamento --- //

type ApontamentoRepo struct {
	ListarPorOrdemFn     func(numero string) ([]model.Apontamento, error)
	RegistrarComOrdensFn func(apontamento model.Apontamento, ordens ...model.OrdemProducao) error

	// Registro da última gravação.
	Registrado     *model.Apontamento
	OrdensGravadas []model.OrdemProducao
}

func (m *ApontamentoRepo) ListarPorOrdem(numero string) ([]model.Apontamento, error) {
	if m.ListarPorOrdemFn == nil {
		return nil, nil
	}
	return m.ListarPorOrdemFn(numero)
}

func (m *ApontamentoRepo) RegistrarComOrdens(apontamento model.Apontamento, ordens ...model.OrdemProducao) error {
	m.Registrado = &apontamento
	m.OrdensGravadas = ordens
	if m.RegistrarComOrdensFn == nil {
		return nil
	}
	return m.RegistrarComOrdensFn(apontamento, ordens...)
}

// --- Linha de produção --- //

type LinhaRepo struct {
	ListarFn          func() ([]model.LinhaProducao, error)
	BuscarPorCodigoFn func(codigo string) (model.LinhaProducao, error)
}

func (m *LinhaRepo) Listar() ([]model.LinhaProducao, error) {
	if m.ListarFn == nil {
		return nil, nil
	}
	return m.ListarFn()
}

func (m *LinhaRepo) BuscarPorCodigo(codigo string) (model.LinhaProducao, error) {
	if m.BuscarPorCodigoFn == nil {
		return model.LinhaProducao{Codigo: codigo}, nil
	}
	return m.BuscarPorCodigoFn(codigo)
}

// --- Recurso --- //

type RecursoRepo struct {
	ListarFn         func(filtro repository.FiltroRecursos) ([]model.Recurso, error)
	ListarPorLinhaFn func(linha string) ([]model.Recurso, error)
}

func (m *RecursoRepo) Listar(filtro repository.FiltroRecursos) ([]model.Recurso, error) {
	if m.ListarFn == nil {
		return nil, nil
	}
	return m.ListarFn(filtro)
}

func (m *RecursoRepo) ListarPorLinha(linha string) ([]model.Recurso, error) {
	if m.ListarPorLinhaFn == nil {
		return nil, nil
	}
	return m.ListarPorLinhaFn(linha)
}

// --- Material --- //

type MaterialRepo struct {
	ListarFn func(filtro repository.FiltroMateriais) ([]model.Material, error)
}

func (m *MaterialRepo) Listar(filtro repository.FiltroMateriais) ([]model.Material, error) {
	if m.ListarFn == nil {
		return nil, nil
	}
	return m.ListarFn(filtro)
}

// --- Cenário --- //

// Cenario devolve sempre o mesmo cenário (ou erro) e conta as chamadas.
type Cenario struct {
	Cenario  *regras.Cenario
	Err      error
	Chamadas int
}

func (m *Cenario) Carregar() (*regras.Cenario, error) {
	m.Chamadas++
	if m.Err != nil {
		return nil, m.Err
	}
	if m.Cenario == nil {
		return &regras.Cenario{}, nil
	}
	return m.Cenario, nil
}
