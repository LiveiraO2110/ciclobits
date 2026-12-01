package usecase

import (
	"errors"
	"net/http"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"
)

func TestListarMateriais(t *testing.T) {
	var recebido repository.FiltroMateriais
	repo := &mocks.MaterialRepo{ListarFn: func(f repository.FiltroMateriais) ([]model.Material, error) {
		recebido = f
		m := testutil.MaterialM001
		m.PrazoReposicaoDias = testutil.Ptr[int16](7)
		return []model.Material{m, testutil.MaterialM002}, nil
	}}

	materiais, err := NewListarMateriais(repo).Listar(repository.FiltroMateriais{Tipo: model.TipoComponente})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if recebido.Tipo != model.TipoComponente {
		t.Fatalf("filtro repassado = %+v", recebido)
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
	materiais, err := NewListarMateriais(&mocks.MaterialRepo{}).Listar(repository.FiltroMateriais{})
	if err != nil || materiais == nil || len(materiais) != 0 {
		t.Fatalf("esperava lista vazia não nil, veio %v / %v", materiais, err)
	}
}

func TestListarMateriaisErroDoRepositorio(t *testing.T) {
	falha := errors.New("falha no banco")
	repo := &mocks.MaterialRepo{ListarFn: func(repository.FiltroMateriais) ([]model.Material, error) { return nil, falha }}

	materiais, err := NewListarMateriais(repo).Listar(repository.FiltroMateriais{})
	if !errors.Is(err, falha) {
		t.Fatalf("esperava o erro do repositório, veio %v", err)
	}
	if len(materiais) != 0 {
		t.Fatalf("não deveria retornar materiais: %v", materiais)
	}
}

func TestListarMateriaisTipoInvalido(t *testing.T) {
	repo := &mocks.MaterialRepo{ListarFn: func(repository.FiltroMateriais) ([]model.Material, error) {
		t.Fatal("tipo inválido não deveria consultar o repositório")
		return nil, nil
	}}
	_, err := NewListarMateriais(repo).Listar(repository.FiltroMateriais{Tipo: "parafuso"})
	e := testutil.ExigirErro(t, err, http.StatusBadRequest, "TIPO_INVALIDO")
	testutil.ExigirCampoNoDetalhe(t, e, "tipo")
}
