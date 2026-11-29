package mapper

import (
	"testing"

	"ciclobits/data/seed"
	"ciclobits/internal/app/persistence/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func dbComSeed(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:?_pragma=foreign_keys(1)"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.LinhaProducao{}, &model.Recurso{}, &model.Material{}, &model.Produto{}, &model.RoteiroEtapa{},
		&model.EstruturaProduto{}, &model.Componente{}, &model.Estoque{}, &model.Pedido{},
		&model.OrdemProducao{}, &model.Apontamento{},
	); err != nil {
		t.Fatal(err)
	}
	if _, err := seed.Popular(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestProdutoComPreload(t *testing.T) {
	db := dbComSeed(t)
	var m model.Produto
	if err := db.Preload("LinhaProducao").Preload("Roteiro.Recurso.LinhaProducao").First(&m, "codigo = ?", "P001").Error; err != nil {
		t.Fatal(err)
	}
	e := ToProdutoEntity(m)
	if e.LinhaProducao == nil || e.LinhaProducao.Nome == "" {
		t.Fatal("linha do produto deveria vir completa")
	}
	if len(e.Roteiro) != 4 || e.Roteiro[0].Recurso.Descricao == "" || e.Roteiro[0].ProdutoCodigo != "P001" {
		t.Fatalf("roteiro mal mapeado: %+v", e.Roteiro)
	}
	volta := ToProdutoModel(e)
	if *volta.LinhaCodigo != "L1" || volta.Roteiro[0].RecursoCodigo != "R01" || volta.Roteiro[0].ProdutoCodigo != "P001" {
		t.Fatalf("ida e volta falhou: %+v", volta)
	}
}

func TestOrdemSemPreloadUsaFK(t *testing.T) {
	db := dbComSeed(t)
	var ordens []model.OrdemProducao
	if err := db.Find(&ordens).Error; err != nil {
		t.Fatal(err)
	}
	for _, m := range ordens {
		e := ToOrdemProducaoEntity(m)
		if e.Produto.Codigo != m.ProdutoCodigo || e.LinhaProducao.Codigo != m.LinhaCodigo {
			t.Fatalf("%s: FK perdida", m.Numero)
		}
		if (m.PedidoNumero == nil) != (e.Pedido == nil) {
			t.Fatalf("%s: pedido nulo mal mapeado", m.Numero)
		}
		volta := ToOrdemProducaoModel(e)
		if (volta.PedidoNumero == nil) != (m.PedidoNumero == nil) {
			t.Fatalf("%s: pedido perdido na volta", m.Numero)
		}
	}
}
