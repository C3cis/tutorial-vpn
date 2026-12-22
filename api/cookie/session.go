package cookie

import "github.com/gin-gonic/gin"

func Session(c *gin.Context) string {
	token, _ := c.Cookie(hostName(sessionName))

	return token
}
