package integracao

import (
	"net/http"
	"testing"
)

// contagens devolve o número de linhas (inclusive soft-deleted) de cada tabela do seed.
func (a *ambiente) contagens() map[string]int64 {
	a.t.Helper()
	var tabelas []string
	if err := a.db.Raw("SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'").Scan(&tabelas).Error; err != nil {
		a.t.Fatalf("listar tabelas: %v", err)
	}
	c := map[string]int64{}
	for _, tb := range tabelas {
		var n int64
		if err := a.db.Table(tb).Count(&n).Error; err != nil {
			a.t.Fatalf("contar %s: %v", tb, err)
		}
		c[tb] = n
	}
	return c
}

func (a *ambiente) restaurar() {
	a.t.Helper()
	r := a.post("/admin/restaurar-dados", nil).exigirStatus(http.StatusNoContent)
	if len(r.Corpo) != 0 {
		a.t.Fatalf("204 não deve ter corpo, veio: %s", r.Corpo)
	}
}

func TestIntegracaoAdmin_RestaurarDados(t *testing.T) {
	t.Run("descarta alterações e volta ao seed", func(t *testing.T) {
		a := novoAmbiente(t)
		contagensSeed := a.contagens()
		var ordensSeed, op2Seed, apsSeed any
		a.get("/ordens-producao").exigirStatus(http.StatusOK).decodificar(&ordensSeed)
		a.get("/ordens-producao/OP-0002").exigirStatus(http.StatusOK).decodificar(&op2Seed)
		a.get("/ordens-producao/OP-0002/apontamentos").exigirStatus(http.StatusOK).decodificar(&apsSeed)
		var dashSeed any
		a.get("/dashboard").exigirStatus(http.StatusOK).decodificar(&dashSeed)

		// Alterações via API.
		a.post("/ordens-producao", comCampos(ordemValida(), map[string]any{"numero": "OP-0900"})).
			exigirStatus(http.StatusCreated)
		a.post("/ordens-producao/OP-0002/apontamentos", map[string]any{
			"data": "2026-11-13", "quantidade_produzida": 5, "quantidade_refugada": 1,
		}).exigirStatus(http.StatusCreated)
		// Alterações direto no banco, inclusive soft delete.
		a.exec("UPDATE produtos SET descricao = 'alterado' WHERE 1 = 1")
		a.exec("UPDATE pedidos SET deleted_at = '2026-11-11 00:00:00' WHERE 1 = 1")

		a.restaurar()

		a.get("/ordens-producao/OP-0900").exigirErro(http.StatusNotFound, "")
		igualProfundo(t, "contagens", a.contagens(), contagensSeed)

		var ordens, op2, aps, dash any
		a.get("/ordens-producao").exigirStatus(http.StatusOK).decodificar(&ordens)
		a.get("/ordens-producao/OP-0002").exigirStatus(http.StatusOK).decodificar(&op2)
		a.get("/ordens-producao/OP-0002/apontamentos").exigirStatus(http.StatusOK).decodificar(&aps)
		a.get("/dashboard").exigirStatus(http.StatusOK).decodificar(&dash)
		igualProfundo(t, "ordens", ordens, ordensSeed)
		igualProfundo(t, "OP-0002", op2, op2Seed)
		igualProfundo(t, "apontamentos OP-0002", aps, apsSeed)
		igualProfundo(t, "dashboard", dash, dashSeed)

		var alterados int64
		a.db.Table("produtos").Where("descricao = ?", "alterado").Count(&alterados)
		igual(t, "produtos alterados", alterados, int64(0))
	})

	t.Run("dois restaurar seguidos funcionam", func(t *testing.T) {
		a := novoAmbiente(t)
		contagensSeed := a.contagens()
		a.restaurar()
		a.restaurar()
		igualProfundo(t, "contagens", a.contagens(), contagensSeed)

		// Ainda aceita alterações e restaura de novo.
		a.post("/ordens-producao", ordemValida()).exigirStatus(http.StatusCreated)
		a.restaurar()
		igualProfundo(t, "contagens", a.contagens(), contagensSeed)
	})
}
