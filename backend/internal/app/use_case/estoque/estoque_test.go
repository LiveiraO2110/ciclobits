package usecase

import (
	"errors"
	"net/http"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/testutil"

	"gorm.io/gorm"
)

var errBanco = errors.New("falha no banco")

// fakeEstoque é um repositório de estoque em memória, indexado pelo código do material.
type fakeEstoque struct {
	itens     map[string]model.Estoque
	ordem     []string
	errListar error
	errBuscar error
	errSalvar error
	salvos    []model.Estoque
}

func novoFakeEstoque() *fakeEstoque {
	f := &fakeEstoque{itens: map[string]model.Estoque{}}
	f.adicionar(model.Estoque{MaterialCodigo: "M001", Material: testutil.MaterialM001,
		QuantidadeDisponivel: 10, QuantidadeReservada: 2, EstoqueMinimo: 5, DataAtualizacao: testutil.Data("2026-11-01")})
	f.adicionar(model.Estoque{MaterialCodigo: "M002", Material: testutil.MaterialM002,
		QuantidadeDisponivel: 30.1, QuantidadeReservada: 0, EstoqueMinimo: 15, DataAtualizacao: testutil.Data("2026-11-05")})
	return f
}

func (f *fakeEstoque) adicionar(e model.Estoque) {
	f.itens[e.MaterialCodigo] = e
	f.ordem = append(f.ordem, e.MaterialCodigo)
}

func (f *fakeEstoque) Listar() ([]model.Estoque, error) {
	if f.errListar != nil {
		return nil, f.errListar
	}
	r := make([]model.Estoque, 0, len(f.ordem))
	for _, c := range f.ordem {
		r = append(r, f.itens[c])
	}
	return r, nil
}

func (f *fakeEstoque) BuscarPorMaterial(codigo string) (model.Estoque, error) {
	if f.errBuscar != nil {
		return model.Estoque{}, f.errBuscar
	}
	e, ok := f.itens[codigo]
	if !ok {
		return model.Estoque{}, gorm.ErrRecordNotFound
	}
	return e, nil
}

func (f *fakeEstoque) Salvar(e model.Estoque) error {
	if f.errSalvar != nil {
		return f.errSalvar
	}
	f.salvos = append(f.salvos, e)
	f.itens[e.MaterialCodigo] = e
	return nil
}

// --- Listar --- //

func TestListarEstoque(t *testing.T) {
	f := novoFakeEstoque()
	itens, err := NewListarEstoque(f).Listar()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(itens) != 2 {
		t.Fatalf("esperava 2 itens, veio %d", len(itens))
	}
	m1 := itens[0]
	if m1.Material.Codigo != "M001" || m1.Material.Descricao != "Quadro alumínio" {
		t.Fatalf("material = %+v", m1.Material)
	}
	if m1.QuantidadeDisponivel != 10 || m1.QuantidadeReservada != 2 || m1.EstoqueMinimo != 5 {
		t.Fatalf("quantidades = %+v", m1)
	}
	if !m1.DataAtualizacao.Equal(testutil.Data("2026-11-01")) {
		t.Fatalf("data_atualizacao = %v", m1.DataAtualizacao)
	}
	if itens[1].Material.Codigo != "M002" {
		t.Fatalf("ordem = %v, %v", itens[0].Material.Codigo, itens[1].Material.Codigo)
	}
}

func TestListarEstoqueVazio(t *testing.T) {
	f := &fakeEstoque{itens: map[string]model.Estoque{}}
	itens, err := NewListarEstoque(f).Listar()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if itens == nil || len(itens) != 0 {
		t.Fatalf("esperava lista vazia não nula, veio %#v", itens)
	}
}

func TestListarEstoquePropagaErro(t *testing.T) {
	f := novoFakeEstoque()
	f.errListar = errBanco
	if _, err := NewListarEstoque(f).Listar(); !errors.Is(err, errBanco) {
		t.Fatalf("esperava errBanco, veio %v", err)
	}
}

// --- Registrar entrada --- //

func TestRegistrarEntrada(t *testing.T) {
	t.Setenv("DATA_REFERENCIA", "2026-11-11")
	f := novoFakeEstoque()
	e, err := NewRegistrarEntradaEstoque(f).Registrar("M001", 50)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if e.QuantidadeDisponivel != 60 {
		t.Fatalf("quantidade_disponivel = %v, esperado 60", e.QuantidadeDisponivel)
	}
	if e.QuantidadeReservada != 2 || e.EstoqueMinimo != 5 {
		t.Fatalf("reservada/mínimo não deveriam mudar: %+v", e)
	}
	if !e.DataAtualizacao.Equal(testutil.Data("2026-11-11")) {
		t.Fatalf("data_atualizacao = %v, esperado a data de referência", e.DataAtualizacao)
	}
	if e.Material.Codigo != "M001" || e.Material.Descricao != "Quadro alumínio" {
		t.Fatalf("material = %+v", e.Material)
	}
	if len(f.salvos) != 1 {
		t.Fatalf("esperava 1 gravação, veio %d", len(f.salvos))
	}
	s := f.salvos[0]
	if s.MaterialCodigo != "M001" || s.QuantidadeDisponivel != 60 || !s.DataAtualizacao.Equal(testutil.Data("2026-11-11")) {
		t.Fatalf("gravado = %+v", s)
	}
}

func TestRegistrarEntradaUsaDataDeReferencia(t *testing.T) {
	t.Setenv("DATA_REFERENCIA", "2026-12-24")
	f := novoFakeEstoque()
	e, err := NewRegistrarEntradaEstoque(f).Registrar("M002", 1)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !e.DataAtualizacao.Equal(testutil.Data("2026-12-24")) {
		t.Fatalf("data_atualizacao = %v", e.DataAtualizacao)
	}
}

func TestRegistrarEntradaFracionadaArredonda(t *testing.T) {
	f := novoFakeEstoque()
	// 30.1 + 0.2 em ponto flutuante = 30.300000000000004.
	e, err := NewRegistrarEntradaEstoque(f).Registrar("M002", 0.2)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if e.QuantidadeDisponivel != 30.3 {
		t.Fatalf("quantidade_disponivel = %v, esperado 30.3", e.QuantidadeDisponivel)
	}
	if f.salvos[0].QuantidadeDisponivel != 30.3 {
		t.Fatalf("gravado = %v", f.salvos[0].QuantidadeDisponivel)
	}
}

func TestRegistrarEntradaEntradasSucessivasSomam(t *testing.T) {
	f := novoFakeEstoque()
	uc := NewRegistrarEntradaEstoque(f)
	for _, q := range []float64{5, 2.5} {
		if _, err := uc.Registrar("M001", q); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
	}
	if f.itens["M001"].QuantidadeDisponivel != 17.5 {
		t.Fatalf("quantidade_disponivel = %v, esperado 17.5", f.itens["M001"].QuantidadeDisponivel)
	}
}

func TestRegistrarEntradaQuantidadeInvalida(t *testing.T) {
	for _, q := range []float64{0, -1, -0.001} {
		f := novoFakeEstoque()
		_, err := NewRegistrarEntradaEstoque(f).Registrar("M001", q)
		e := testutil.ExigirErro(t, err, http.StatusBadRequest, "QUANTIDADE_INVALIDA")
		testutil.ExigirCampoNoDetalhe(t, e, "quantidade")
		if len(f.salvos) != 0 {
			t.Fatalf("quantidade %v: não deveria gravar", q)
		}
	}
}

func TestRegistrarEntradaMaterialNaoEncontrado(t *testing.T) {
	f := novoFakeEstoque()
	_, err := NewRegistrarEntradaEstoque(f).Registrar("M999", 10)
	testutil.ExigirErro(t, err, http.StatusNotFound, "MATERIAL_NAO_ENCONTRADO")
	if len(f.salvos) != 0 {
		t.Fatal("não deveria gravar")
	}
}

func TestRegistrarEntradaPropagaErros(t *testing.T) {
	t.Run("busca", func(t *testing.T) {
		f := novoFakeEstoque()
		f.errBuscar = errBanco
		if _, err := NewRegistrarEntradaEstoque(f).Registrar("M001", 1); !errors.Is(err, errBanco) {
			t.Fatalf("esperava errBanco, veio %v", err)
		}
	})
	t.Run("gravação", func(t *testing.T) {
		f := novoFakeEstoque()
		f.errSalvar = errBanco
		if _, err := NewRegistrarEntradaEstoque(f).Registrar("M001", 1); !errors.Is(err, errBanco) {
			t.Fatalf("esperava errBanco, veio %v", err)
		}
	})
}
