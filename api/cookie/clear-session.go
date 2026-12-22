package cookie

import "github.com/gin-gonic/gin"

func ClearSession(c *gin.Context) {
	set(c, hostName(sessionName), "", -1)
}
