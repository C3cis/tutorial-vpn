package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/sso"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func ValidateSession(c *gin.Context) {
	session, err := resolveSession(c)
	if errors.Is(err, sso.ErrSessaoInvalida) {
		c.AbortWithStatusJSON(400, gin.H{"message": "sessao_invalida"})

		return
	}

	if err != nil {
		util.Sentry(c, err)
		c.AbortWithStatusJSON(503, gin.H{"message": "sso_indisponivel"})

		return
	}

	c.Set("usuarioId", session.UsuarioId)
	c.Set("level", level(session.Groups))
	c.Next()
}
