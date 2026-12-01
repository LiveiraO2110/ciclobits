package db

import (
	"ciclobits/internal/app/persistence/model"

	"gorm.io/gorm"
)

// Migrar cria/atualiza as tabelas de todos os models (usado pelo programa de
// migração e pelos testes de integração).
func Migrar(database *gorm.DB) error {
	return database.AutoMigrate(
		&model.LinhaProducao{},
		&model.Recurso{},
		&model.Material{},
		&model.Produto{},
		&model.RoteiroEtapa{},
		&model.EstruturaProduto{},
		&model.Componente{},
		&model.Estoque{},
		&model.Pedido{},
		&model.OrdemProducao{},
		&model.Apontamento{},
	)
}
