package entity

import "github.com/google/uuid"

type RoteiroEntity struct {
	ID               uuid.UUID
	ProdutoCodigo    string // só o código: a etapa já vive dentro de ProdutoEntity.Roteiro
	Sequencia        int
	Recurso          RecursoEntity
	TempoUnitarioMin float64
}
