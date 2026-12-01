package mapper

import "math"

// arredondar evita ruído de ponto flutuante nas respostas (mesma regra de
// regras.Arredondar, que não pode ser importado aqui: regras depende de mapper).
func arredondar(v float64) float64 {
	return math.Round(v*1000) / 1000
}
