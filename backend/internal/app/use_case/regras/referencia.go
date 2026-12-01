// Package regras reúne as regras de negócio compartilhadas entre os use cases
// (data de referência, cálculos de ordens e reserva de materiais).
package regras

import (
	"log"
	"os"
	"time"
	_ "time/tzdata"
)

const layoutData = "2006-01-02"

// DataReferencia é o "hoje" do sistema. Vem da variável DATA_REFERENCIA (AAAA-MM-DD);
// se ausente ou inválida, usa a data atual no fuso local do sistema.
func DataReferencia() time.Time {
	valor := os.Getenv("DATA_REFERENCIA")
	if valor != "" {
		if d, err := time.Parse(layoutData, valor); err == nil {
			return d
		}
		log.Printf("DATA_REFERENCIA inválida (%q); usando a data atual do sistema", valor)
	}
	agora := time.Now()
	return time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, time.UTC)
}

// DiasEntre retorna o número de dias de `de` até `ate` (negativo se `ate` for anterior).
func DiasEntre(de, ate time.Time) int {
	a := time.Date(de.Year(), de.Month(), de.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(ate.Year(), ate.Month(), ate.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}
