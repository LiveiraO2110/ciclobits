package routes

import (
	"ciclobits/internal/bootstrap"

	"github.com/gin-gonic/gin"
)

func InitRoutes(app *bootstrap.App, r *gin.Engine) {

	api := r.Group("api").Group("v1")

	//Vamos definir as rotas na hora de criar o contrato
	api.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })

	// --- Dashboard --- //
	api.GET("/dashboard", app.Dashboard.Controller.Obter)

	// --- Produtos --- //
	api.GET("/produtos", app.Produto.Controller.Listar)
	api.GET("/produtos/:codigo", app.Produto.Controller.BuscarId)
	api.GET("/produtos/:codigo/estrutura", app.Produto.Controller.BuscarEstrutura)
	api.POST("/produtos/:codigo/simulacao", app.Produto.Controller.Simular)

	// --- Materiais --- //
	api.GET("/materiais", app.Material.Controller.Listar)

	// --- Pedidos --- //
	api.GET("/pedidos", app.Pedido.Controller.Listar)
	api.POST("/pedidos", app.Pedido.Controller.Criar)
	api.GET("/pedidos/:numero", app.Pedido.Controller.Obter)

	// --- Estoque --- //
	api.GET("/estoque", app.Estoque.Controller.Listar)
	api.POST("/estoque/:material/entrada", app.Estoque.Controller.RegistrarEntrada)

	// --- Necessidades --- //
	api.POST("/necessidades/calcular", app.Necessidade.Controller.Calcular)

	// --- Ordens de Produção --- //
	api.GET("/ordens-producao", app.OrdensProducao.Controller.Listar)
	api.POST("/ordens-producao", app.OrdensProducao.Controller.Criar)
	api.GET("/ordens-producao/:numero", app.OrdensProducao.Controller.Obter)
	api.PATCH("/ordens-producao/:numero", app.OrdensProducao.Controller.Editar)
	api.GET("/ordens-producao/:numero/apontamentos", app.OrdensProducao.Controller.ListarApontamentos)
	api.POST("/ordens-producao/:numero/apontamentos", app.OrdensProducao.Controller.RegistrarApontamento)

	// --- Linhas de Produção --- //
	api.GET("/linhas-producao", app.LinhaProducao.Controller.Listar)
	api.GET("/linhas-producao/:codigo", app.LinhaProducao.Controller.Obter)

	// --- Recursos --- //
	api.GET("/recursos", app.Recurso.Controller.Listar)

	// --- Administração --- //
	api.POST("/admin/restaurar-dados", app.Administracao.Controller.Restaurar)
}
