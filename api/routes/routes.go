package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/controller/auth"
	"github.com/C3cis/tutorial-vpn/api/controller/fetch"
	"github.com/C3cis/tutorial-vpn/api/controller/insert"
	"github.com/C3cis/tutorial-vpn/api/controller/remove"
	"github.com/C3cis/tutorial-vpn/api/controller/update"
	"github.com/C3cis/tutorial-vpn/api/middleware"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/healthcheck", fetch.HealthCheck)

	server.Use(middleware.CrossOrigin())

	server.NoRoute(func(c *gin.Context) {
		c.AbortWithStatusJSON(404, gin.H{
			"message": "Rota não encontrada",
		})
	})

	// ** Login no SSO
	server.GET("/auth/login", auth.Login)
	server.GET("/auth/callback", auth.Callback)
	server.POST("/auth/logout", auth.Logout)

	// ** Sessão opcional
	publico := server.Group("/", middleware.OptionalSession)
	publico.GET("/session", fetch.Session)

	// ** Tutorial público
	server.GET("/tutorial", fetch.Tutorial)
	server.GET("/arquivo/:nome", fetch.Arquivo)
	server.GET("/ovpn", fetch.Ovpn)
	server.GET("/ovpn/baixar", fetch.BaixarOvpn)

	// ** Administração
	admin := server.Group("/admin", middleware.ValidateSession, middleware.AdminOnly)
	admin.GET("/sistemas", fetch.Sistemas)
	admin.GET("/sistema/:chave", fetch.Sistema)
	admin.PUT("/sistema/:chave", update.Sistema)
	admin.POST("/sistema/:chave/publicar", insert.Publicacao)
	admin.POST("/video", insert.Video)
	admin.POST("/imagem", insert.Imagem)
	admin.POST("/ovpn", insert.Ovpn)
	admin.PUT("/ovpn", update.Ovpn)
	admin.GET("/tutorial/:sistema", fetch.Editor)
	admin.POST("/tutorial/:sistema/:variante/passo", insert.Passo)
	admin.PUT("/tutorial/:sistema/:variante/ordem", update.Ordem)
	admin.POST("/tutorial/:sistema/extra", insert.TutorialExtra)
	admin.DELETE("/tutorial/:sistema/extra", remove.TutorialExtra)
	admin.PUT("/tutorial/:sistema/:variante", update.Variante)
	admin.PUT("/passo/:id", update.Passo)
	admin.DELETE("/passo/:id", remove.Passo)
	admin.GET("/historico", fetch.Historico)
}
