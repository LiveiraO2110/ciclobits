package usecase

import (
	"ciclobits/data/seed"

	"gorm.io/gorm"
)

// RestaurarDados descarta todas as alterações e recarrega os dados do seed (POST /admin/restaurar-dados).
// Recebe o *gorm.DB diretamente pois atua sobre todas as tabelas em uma única transação.
type RestaurarDados struct {
	db *gorm.DB
}

func NewRestaurarDados(db *gorm.DB) *RestaurarDados {
	return &RestaurarDados{db: db}
}

// Restaurar apaga todos os dados (inclusive os com soft delete) e reinsere o seed.
// Em caso de erro a transação é desfeita e os dados atuais são mantidos.
func (u *RestaurarDados) Restaurar() error {
	return seed.Restaurar(u.db)
}
