package cookie

import "github.com/C3cis/tutorial-vpn/api/env"

func hostName(name string) string {
	if env.C.Production {
		return "__Host-" + name
	}

	return name
}
