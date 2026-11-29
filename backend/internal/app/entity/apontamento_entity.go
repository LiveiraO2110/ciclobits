package entity

import "time"

type ApontamentoEntity struct {
	ID                  uint
	OrdemProducaoNumero string
	Data                time.Time
	QuantidadeProduzida int16
	QuantidadeRefugada  int16
}
