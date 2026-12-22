package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/cookie"
	"github.com/C3cis/tutorial-vpn/api/sso"
	"github.com/C3cis/tutorial-vpn/api/util"
)

type logoutRes struct {
	Url string `json:"url"`
}

func Logout(c *gin.Context) {
	token := cookie.Session(c)
	if token != "" {
		err := sso.Revoke(c.Request.Context(), token)
		if err != nil {
			util.Sentry(c, err)
		}
	}

	cookie.ClearSession(c)

	c.JSON(200, logoutRes{Url: sso.LogoutURL()})
}
