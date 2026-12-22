package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/cookie"
	"github.com/C3cis/tutorial-vpn/api/sso"
)

func resolveSession(c *gin.Context) (sso.Session, error) {
	token := cookie.Session(c)
	if token == "" {
		return sso.Session{}, sso.ErrSessaoInvalida
	}

	session, err := sso.CheckSession(c.Request.Context(), token, groups())
	if errors.Is(err, sso.ErrSessaoInvalida) {
		cookie.ClearSession(c)

		return sso.Session{}, err
	}

	if err != nil {
		return sso.Session{}, err
	}

	// o token novo vai só para o navegador: até o fim desta request vale o que veio no cookie
	if session.Rotated != "" {
		cookie.SetSession(c, session.Rotated, session.ExpiresIn)
	}

	return session, nil
}
