package auth

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/cookie"
	"github.com/C3cis/tutorial-vpn/api/sso"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Callback(c *gin.Context) {
	state := c.Query("state")

	c.Header("Cache-Control", "no-store")

	attempt, ok := cookie.GetLoginAttempt(c, state)
	if !ok {
		if c.Query("error") != "" {
			c.Redirect(302, util.AppPath("/"))

			return
		}

		retryLogin(c, cookie.LoginAttempt{ReturnPath: "/"}, state)

		return
	}

	cookie.ClearLoginAttempt(c, state)

	if c.Query("iss") != util.GetSsoUrl() {
		fail(c, attempt)

		return
	}

	code := c.Query("code")
	if code == "" {
		fail(c, attempt)

		return
	}

	token, expiresIn, err := sso.ExchangeCode(c.Request.Context(), code, attempt.CodeVerifier)
	if errors.Is(err, sso.ErrCodigoInvalido) {
		retryLogin(c, attempt, state)

		return
	}

	if err != nil {
		util.Sentry(c, err)
		fail(c, attempt)

		return
	}

	cookie.SetSession(c, token, expiresIn)

	c.Redirect(302, util.AppPath(attempt.ReturnPath))
}
