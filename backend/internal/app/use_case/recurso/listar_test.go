package usecase

import (
	"errors"
	"strings"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"
)

func TestListarRecursos(t *testing.T) {
	repo := &mocks.RecursoRepo{ListarFn: func() ([]model.Recurso, error) {
		return []model.Recurso{
			{Codigo: "R01", Descricao: "Corte", Tipo: "maquina", CapacidadeHorasDia: 8, Status: model.RecursoDisponivel, LinhaCodigo: testutil.Ptr("L1")},
			{Codigo: "R09", Descricao: "Inspeção", Tipo: "posto", CapacidadeHorasDia: 4.5, Status: model.RecursoManutencao},
		}, nil
	}}

	recursos, err := NewListarRecursos(repo).Listar()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(recursos) != 2 {
		t.Fatalf("esperava 2 recursos, veio %d", len(recursos))
	}
	r := recursos[0]
	if r.Codigo != "R01" || r.Descricao != "Corte" || r.CapacidadeHorasDia != 8 || r.Status != model.RecursoDisponivel {
		t.Fatalf("recurso mal mapeado: %+v", r)
	}
	if r.LinhaProducao == nil || r.LinhaProducao.Codigo != "L1" {
		t.Fatalf("linha do recurso perdida: %+v", r.LinhaProducao)
	}
	if recursos[1].LinhaProducao != nil {
		t.Fatal("recurso sem linha deveria ficar com linha nula")
	}
}

// O contrato (GET /recursos) responde 200 com lista vazia quando não há recursos,
// mas o use case atual devolve erro. O teste documenta o comportamento atual.
func TestListarRecursosVazioRetornaErro(t *testing.T) {
	recursos, err := NewListarRecursos(&mocks.RecursoRepo{}).Listar()
	if err == nil || !strings.Contains(err.Error(), "Nenhum recurso") {
		t.Fatalf("esperava erro de lista vazia, veio %v", err)
	}
	if recursos == nil || len(recursos) != 0 {
		t.Fatalf("esperava lista vazia não nil, veio %v", recursos)
	}
}

func TestListarRecursosErroDoRepositorio(t *testing.T) {
	repo := &mocks.RecursoRepo{ListarFn: func() ([]model.Recurso, error) { return nil, errors.New("falha no banco") }}
	_, err := NewListarRecursos(repo).Listar()
	if err == nil || !strings.Contains(err.Error(), "falha no banco") {
		t.Fatalf("esperava erro com a causa original, veio %v", err)
	}
}
