package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func novoDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Produto{}, &RoteiroEtapa{}, &Recurso{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestProdutoCodigoInvalido(t *testing.T) {
	db := novoDB(t)
	err := db.Create(&Produto{Codigo: "X12"}).Error

	if err == nil {
		t.Fatal("esperava erro do CHECK para código fora do padrão P000")
	}
}

func novoDBCompleto(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&LinhaProducao{}, &Recurso{}, &Material{}, &Produto{}, &RoteiroEtapa{},
		&EstruturaProduto{}, &Componente{}, &Estoque{}, &Pedido{}, &OrdemProducao{}, &Apontamento{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestLinhaCodigo(t *testing.T) {
	db := novoDBCompleto(t)
	for _, c := range []string{"L1", "L12"} {
		if err := db.Create(&LinhaProducao{Codigo: c, CapacidadeUnDia: 1}).Error; err != nil {
			t.Fatalf("código %s deveria ser aceito: %v", c, err)
		}
	}
	for _, c := range []string{"X1", "L", "L123"} {
		if err := db.Create(&LinhaProducao{Codigo: c, CapacidadeUnDia: 1}).Error; err == nil {
			t.Fatalf("código %s deveria ser rejeitado", c)
		}
	}
}

func TestQuantidadesNegativasRejeitadas(t *testing.T) {
	db := novoDBCompleto(t)
	if err := db.Create(&Material{Codigo: "M001"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&Estoque{MaterialCodigo: "M001", QuantidadeReservada: -1}).Error; err == nil {
		t.Fatal("esperava erro do CHECK para quantidade_reservada negativa")
	}
}
