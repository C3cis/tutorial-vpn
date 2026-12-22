package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/cookie"
	"github.com/C3cis/tutorial-vpn/api/util"
)

func fail(c *gin.Context, attempt cookie.LoginAttempt) {
	if attempt.Silent {
		c.Redirect(302, util.AppPath(attempt.ReturnPath))

		return
	}

	c.Redirect(302, util.AppPath("/login-erro?motivo=falha"))
}
