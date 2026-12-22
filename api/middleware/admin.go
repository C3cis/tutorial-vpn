package middleware

import "github.com/gin-gonic/gin"

func AdminOnly(c *gin.Context) {
	if c.GetString("level") != "Administrador" {
		c.AbortWithStatusJSON(403, gin.H{"message": "Você não tem permissão para executar essa ação"})

		return
	}

	c.Next()
}
