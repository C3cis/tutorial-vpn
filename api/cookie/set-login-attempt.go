package cookie

import (
	"encoding/base64"
	"encoding/json"

	"github.com/gin-gonic/gin"
)

func SetLoginAttempt(c *gin.Context, attempt LoginAttempt) error {
	value, err := json.Marshal(attempt)
	if err != nil {
		return err
	}

	set(c, loginAttemptName(attempt.State), base64.RawURLEncoding.EncodeToString(value), loginMaxAge)

	return nil
}
