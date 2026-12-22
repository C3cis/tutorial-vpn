package cookie

import "github.com/gin-gonic/gin"

// SetSession só é chamada no callback e com o token rodado. Regravar o token que veio no request vira reuso no SSO.
func SetSession(c *gin.Context, token string, expiresIn int) {
	set(c, hostName(sessionName), token, max(expiresIn, 1))
}
