package cookie

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"

	"github.com/gin-gonic/gin"
)

func GetLoginAttempt(c *gin.Context, state string) (LoginAttempt, bool) {
	raw, err := c.Cookie(loginAttemptName(state))
	if err != nil || raw == "" {
		return LoginAttempt{}, false
	}

	value, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return LoginAttempt{}, false
	}

	var attempt LoginAttempt

	err = json.Unmarshal(value, &attempt)
	if err != nil {
		return LoginAttempt{}, false
	}

	if subtle.ConstantTimeCompare([]byte(attempt.State), []byte(state)) != 1 {
		return LoginAttempt{}, false
	}

	return attempt, true
}
