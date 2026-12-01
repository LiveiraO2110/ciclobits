package entity

import "github.com/google/uuid"

type EstruturaProdutoEntity struct {
	ID          uuid.UUID
	Produto     ProdutoEntity
	Componentes []ComponenteEntity
}

type ComponenteEntity struct {
	ID              uuid.UUID
	Material        MaterialEntity
	Quantidade      float64
	PerdaPercentual *float64

	// Preenchidos apenas por GET /produtos/{codigo}/estrutura.
	SaldoLivre    float64
	TambemUsadoEm []string
}
