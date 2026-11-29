package usecase

import "gorm.io/gorm"

// RestaurarDados descarta todas as alterações e recarrega os dados do seed (POST /admin/restaurar-dados).
// Recebe o *gorm.DB diretamente pois atua sobre todas as tabelas em uma única transação.
type RestaurarDados struct {
	db *gorm.DB
}

func NewRestaurarDados(db *gorm.DB) *RestaurarDados {
	return &RestaurarDados{db: db}
}
