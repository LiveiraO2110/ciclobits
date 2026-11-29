package entity

import (
	"time"

	"github.com/google/uuid"
)

type EstoqueEntity struct {
	ID                   uuid.UUID
	Material             MaterialEntity
	QuantidadeDisponivel float64
	QuantidadeReservada  float64
	EstoqueMinimo        float64
	DataAtualizacao      time.Time
}
