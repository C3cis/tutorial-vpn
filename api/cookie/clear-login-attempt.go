package cookie

import "github.com/gin-gonic/gin"

func ClearLoginAttempt(c *gin.Context, state string) {
	set(c, loginAttemptName(state), "", -1)
}
