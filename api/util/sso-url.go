package util

import "github.com/C3cis/tutorial-vpn/api/env"

func GetSsoUrl() string {
	if env.C.Production {
		return "https://sso.example.com"
	}

	return "https://sso.example.com"
}
