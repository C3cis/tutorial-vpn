package util

// basePath é o app.baseURL do Nuxt: todo redirect do Go para uma página do app passa por ele.
const basePath = "/vpn"

func AppPath(path string) string {
	return basePath + path
}
