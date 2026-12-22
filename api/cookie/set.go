package cookie

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/env"
)

func set(c *gin.Context, name, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(name, value, maxAge, "/", "", env.C.Production, true)
}
