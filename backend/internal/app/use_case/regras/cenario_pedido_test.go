package regras

import "testing"

func TestQuantidadeProduzidaDoPedido(t *testing.T) {
	c := montarPadrao(t)
	casos := map[string]int{
		"PV-001": 0,   // OP-0002 sem produção
		"PV-002": 3,   // OP-0001 com 3 produzidas
		"PV-003": 100, // OP-0004 concluída
		"PV-999": 0,   // pedido inexistente
	}
	for numero, esperado := range casos {
		if got := c.QuantidadeProduzida(numero); got != esperado {
			t.Errorf("QuantidadeProduzida(%s) = %d, esperado %d", numero, got, esperado)
		}
	}
}
