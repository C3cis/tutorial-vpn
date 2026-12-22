package cookie

import "github.com/gin-gonic/gin"

func SetSilent(c *gin.Context) {
	set(c, silentName, "1", silentMaxAge)
}
