package fetch

import "github.com/gin-gonic/gin"

type sessionRes struct {
	UsuarioId string `json:"usuarioId"`
	Level     string `json:"level"`
}

func Session(c *gin.Context) {
	if c.GetBool("ssoIndisponivel") {
		c.AbortWithStatusJSON(503, gin.H{"message": "sso_indisponivel"})

		return
	}

	c.JSON(200, sessionRes{
		UsuarioId: c.GetString("usuarioId"),
		Level:     c.GetString("level"),
	})
}
