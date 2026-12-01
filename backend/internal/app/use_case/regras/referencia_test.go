package regras

import (
	"testing"
	"time"

	"ciclobits/internal/testutil"
)

func TestDataReferencia(t *testing.T) {
	agora := time.Now()
	hoje := testutil.Data(agora.Format(layoutData))
	casos := []struct {
		nome     string
		env      string
		esperado time.Time
	}{
		{"usa a variável de ambiente", "2026-12-01", testutil.Data("2026-12-01")},
		{"sem variável usa a data atual", "", hoje},
		{"valor inválido usa a data atual", "11/11/2026", hoje},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			t.Setenv("DATA_REFERENCIA", c.env)
			if got := DataReferencia(); !got.Equal(c.esperado) {
				t.Fatalf("DataReferencia() = %v, esperado %v", got, c.esperado)
			}
		})
	}
}

func TestDiasEntre(t *testing.T) {
	casos := []struct {
		nome     string
		de, ate  time.Time
		esperado int
	}{
		{"mesmo dia", testutil.Data("2026-11-11"), testutil.Data("2026-11-11"), 0},
		{"dias à frente", testutil.Data("2026-11-11"), testutil.Data("2026-11-15"), 4},
		{"negativo quando ate é anterior", testutil.Data("2026-11-15"), testutil.Data("2026-11-11"), -4},
		{"vira o ano", testutil.Data("2026-12-30"), testutil.Data("2027-01-02"), 3},
		{
			"ignora as horas",
			time.Date(2026, 11, 11, 23, 0, 0, 0, time.UTC),
			time.Date(2026, 11, 12, 1, 0, 0, 0, time.UTC),
			1,
		},
		{
			"ignora o fuso (usa só a data)",
			time.Date(2026, 11, 11, 22, 0, 0, 0, time.FixedZone("BRT", -3*3600)),
			time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC),
			1,
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := DiasEntre(c.de, c.ate); got != c.esperado {
				t.Fatalf("DiasEntre = %d, esperado %d", got, c.esperado)
			}
		})
	}
}
