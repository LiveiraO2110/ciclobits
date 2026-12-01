package usecase

import (
	"errors"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"
)

func TestListarMateriais(t *testing.T) {
	repo := &mocks.MaterialRepo{ListarFn: func() ([]model.Material, error) {
		m := testutil.MaterialM001
		m.PrazoReposicaoDias = testutil.Ptr[int16](7)
		return []model.Material{m, testutil.MaterialM002}, nil
	}}

	materiais, err := NewListarMateriais(repo).Listar()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(materiais) != 2 {
		t.Fatalf("esperava 2 materiais, veio %d", len(materiais))
	}
	m := materiais[0]
	if m.Codigo != "M001" || m.Descricao != "Quadro alumínio" || m.Tipo != model.TipoComponente || m.UnidadeMedida != "UN" {
		t.Fatalf("material mal mapeado: %+v", m)
	}
	if m.PrazoReposicaoDias == nil || *m.PrazoReposicaoDias != 7 {
		t.Fatalf("prazo de reposição perdido: %v", m.PrazoReposicaoDias)
	}
	if materiais[1].PrazoReposicaoDias != nil {
		t.Fatal("prazo nulo deveria continuar nulo")
	}
}

func TestListarMateriaisVazio(t *testing.T) {
	materiais, err := NewListarMateriais(&mocks.MaterialRepo{}).Listar()
	if err != nil || materiais == nil || len(materiais) != 0 {
		t.Fatalf("esperava lista vazia não nil, veio %v / %v", materiais, err)
	}
}

func TestListarMateriaisErroDoRepositorio(t *testing.T) {
	falha := errors.New("falha no banco")
	repo := &mocks.MaterialRepo{ListarFn: func() ([]model.Material, error) { return nil, falha }}

	materiais, err := NewListarMateriais(repo).Listar()
	// O use case troca o erro original por uma mensagem genérica.
	if err == nil || errors.Is(err, falha) {
		t.Fatalf("esperava erro genérico, veio %v", err)
	}
	if len(materiais) != 0 {
		t.Fatalf("não deveria retornar materiais: %v", materiais)
	}
}
