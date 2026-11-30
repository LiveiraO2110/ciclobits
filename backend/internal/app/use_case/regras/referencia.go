// Package regras reúne as regras de negócio compartilhadas entre os use cases
// (data de referência, cálculos de ordens e reserva de materiais).
package regras

import (
	"log"
	"os"
	"time"
)

const layoutData = "2006-01-02"

// dataReferenciaPadrao é a data em que o seed foi "fotografado" (data_atualizacao do estoque).
const dataReferenciaPadrao = "2026-11-11"

// DataReferencia é o "hoje" do sistema. Vem da variável DATA_REFERENCIA (AAAA-MM-DD);
// se ausente ou inválida, usa a data padrão do seed. Nunca usa o relógio do servidor.
func DataReferencia() time.Time {
	valor := os.Getenv("DATA_REFERENCIA")
	if valor != "" {
		if d, err := time.Parse(layoutData, valor); err == nil {
			return d
		}
		log.Printf("DATA_REFERENCIA inválida (%q); usando %s", valor, dataReferenciaPadrao)
	}
	d, _ := time.Parse(layoutData, dataReferenciaPadrao)
	return d
}

// DiasEntre retorna o número de dias de `de` até `ate` (negativo se `ate` for anterior).
func DiasEntre(de, ate time.Time) int {
	a := time.Date(de.Year(), de.Month(), de.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(ate.Year(), ate.Month(), ate.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}
