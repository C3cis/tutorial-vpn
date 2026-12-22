package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/sso"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func OptionalSession(c *gin.Context) {
	session, err := resolveSession(c)
	if errors.Is(err, sso.ErrSessaoInvalida) {
		c.Next()

		return
	}

	if err != nil {
		util.Sentry(c, err)
		c.Set("ssoIndisponivel", true)
		c.Next()

		return
	}

	c.Set("usuarioId", session.UsuarioId)
	c.Set("level", level(session.Groups))
	c.Next()
}
