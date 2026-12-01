package usecase

import (
	"errors"
	"testing"

	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/app/persistence/repository"
	"ciclobits/internal/testutil"
	"ciclobits/internal/testutil/mocks"
)

func TestListarRecursos(t *testing.T) {
	var recebido repository.FiltroRecursos
	repo := &mocks.RecursoRepo{ListarFn: func(f repository.FiltroRecursos) ([]model.Recurso, error) {
		recebido = f
		return []model.Recurso{
			{Codigo: "R01", Descricao: "Corte", Tipo: "maquina", CapacidadeHorasDia: 8, Status: model.RecursoDisponivel, LinhaCodigo: testutil.Ptr("L1")},
			{Codigo: "R09", Descricao: "Inspeção", Tipo: "posto", CapacidadeHorasDia: 4.5, Status: model.RecursoManutencao},
		}, nil
	}}

	recursos, err := NewListarRecursos(repo).Listar(repository.FiltroRecursos{Linha: "L1"})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if recebido.Linha != "L1" {
		t.Fatalf("filtro repassado = %+v", recebido)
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

func TestListarRecursosVazio(t *testing.T) {
	recursos, err := NewListarRecursos(&mocks.RecursoRepo{}).Listar(repository.FiltroRecursos{})
	if err != nil {
		t.Fatalf("lista vazia não é erro: %v", err)
	}
	if recursos == nil || len(recursos) != 0 {
		t.Fatalf("esperava lista vazia não nil, veio %v", recursos)
	}
}

func TestListarRecursosErroDoRepositorio(t *testing.T) {
	falha := errors.New("falha no banco")
	repo := &mocks.RecursoRepo{ListarFn: func(repository.FiltroRecursos) ([]model.Recurso, error) { return nil, falha }}
	if _, err := NewListarRecursos(repo).Listar(repository.FiltroRecursos{}); !errors.Is(err, falha) {
		t.Fatalf("esperava o erro do repositório, veio %v", err)
	}
}
