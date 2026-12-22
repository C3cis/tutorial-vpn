package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/cookie"
	"github.com/C3cis/tutorial-vpn/api/sso"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func Login(c *gin.Context) {
	attempt := cookie.LoginAttempt{
		ReturnPath: util.ReturnPath(c.Query("return")),
		Silent:     c.Query("silent") == "1",
	}

	c.Header("Cache-Control", "no-store")

	if attempt.Silent {
		allowed := cookie.CanTrySilent(c)

		// a marca sai antes de qualquer redirect: é ela que impede o front de tentar de novo em loop
		cookie.SetSilent(c)

		if !allowed {
			c.Redirect(302, util.AppPath(attempt.ReturnPath))

			return
		}
	}

	state, err := util.RandomString(32)
	if err != nil {
		util.Sentry(c, err)
		fail(c, attempt)

		return
	}

	if c.Query("retry") == "1" {
		state = retryPrefix + state
	}

	codeVerifier, err := util.RandomString(32)
	if err != nil {
		util.Sentry(c, err)
		fail(c, attempt)

		return
	}

	attempt.State = state
	attempt.CodeVerifier = codeVerifier

	err = cookie.SetLoginAttempt(c, attempt)
	if err != nil {
		util.Sentry(c, err)
		fail(c, attempt)

		return
	}

	c.Redirect(302, sso.AuthorizeURL(state, codeVerifier, attempt.Silent))
}
