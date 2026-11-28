// Programa de migração: cria/atualiza as tabelas e carrega o seed.
//
// Uso (a partir de backend/):
//
//	go run ./internal/db/migrations          # cria as tabelas e popula se o banco estiver vazio
//	go run ./internal/db/migrations -reset   # apaga todos os dados e recarrega o seed
package main

import (
	"flag"
	"log"

	"ciclobits/data/seed"
	"ciclobits/internal/app/persistence/model"
	"ciclobits/internal/db"

	"github.com/joho/godotenv"
)

func init() {
	godotenv.Load()
}

func main() {
	reset := flag.Bool("reset", false, "apaga todos os dados e recarrega o seed")
	flag.Parse()

	database := db.NewDb()

	err := database.AutoMigrate(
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
	if err != nil {
		log.Fatal("erro na migração: ", err)
	}
	log.Println("tabelas criadas/atualizadas")

	if *reset {
		if err := seed.Restaurar(database); err != nil {
			log.Fatal("erro ao restaurar o seed: ", err)
		}
		log.Println("dados restaurados a partir do seed")
		return
	}

	inseriu, err := seed.Popular(database)
	if err != nil {
		log.Fatal("erro ao popular o seed: ", err)
	}
	if inseriu {
		log.Println("seed carregado")
	} else {
		log.Println("banco já tinha dados; seed não foi carregado (use -reset para recarregar)")
	}
}
