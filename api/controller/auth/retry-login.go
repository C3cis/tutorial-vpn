package auth

import (
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/cookie"
	"github.com/C3cis/tutorial-vpn/api/util"
)

const retryPrefix = "r."

func retryLogin(c *gin.Context, attempt cookie.LoginAttempt, state string) {
	if attempt.Silent || strings.HasPrefix(state, retryPrefix) {
		fail(c, attempt)

		return
	}

	c.Redirect(302, util.AppPath("/go/auth/login?retry=1&return="+url.QueryEscape(attempt.ReturnPath)))
}
