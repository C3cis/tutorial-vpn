package cookie

import "github.com/gin-gonic/gin"

func CanTrySilent(c *gin.Context) bool {
	hint, _ := c.Cookie(hintName)
	silent, _ := c.Cookie(silentName)

	return hint != "" && silent == "" && Session(c) == ""
}
