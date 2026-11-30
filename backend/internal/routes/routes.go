package routes

import (
	"ciclobits/internal/bootstrap"

	"github.com/gin-gonic/gin"
)

func InitRoutes(app *bootstrap.App, r *gin.Engine) {

	api := r.Group("api").Group("v1")

	//Vamos definir as rotas na hora de criar o contrato
	api.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })

	// --- Produtos --- //
	api.GET("/produtos", app.Produto.Controller.Listar)
	api.GET("/produtos/:codigo", app.Produto.Controller.BuscarId)
	api.GET("/produtos/:codigo/estrutura", app.Produto.Controller.BuscarEstrutura)
	// api.POST("/produtos/:codigo/simulacao", app.Produto.Controller)

	// --- Pedidos --- //

	// --- Estoque --- //

	// --- Ordens de Produção --- //

	// --- Linhas de Produção --- //

	// --- Recurso --- //
	api.GET("/recurso")

	// --- Adminstração --- //
}
