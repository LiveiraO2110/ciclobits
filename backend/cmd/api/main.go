package main

import (
	"ciclobits/internal/bootstrap"
	"ciclobits/internal/db"
	"ciclobits/internal/routes"

	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	// O .env é opcional: sem ele, valem as variáveis do ambiente (ex.: Docker) e os padrões.
	if err := godotenv.Load(); err != nil {
		log.Println("arquivo .env não encontrado; usando variáveis de ambiente e valores padrão")
	}
}

func main() {

	db := db.NewDb()
	app := bootstrap.BuiltApp(db)
	r := gin.Default()
	routes.InitRoutes(app, r)

	log.Fatal(r.Run())
}
