package cookie

import (
	"crypto/sha256"
	"encoding/hex"
)

type LoginAttempt struct {
	State        string `json:"state"`
	CodeVerifier string `json:"codeVerifier"`
	ReturnPath   string `json:"returnPath"`
	Silent       bool   `json:"silent"`
}

func loginAttemptName(state string) string {
	sum := sha256.Sum256([]byte(state))

	return hostName(loginName) + hex.EncodeToString(sum[:8])
}
