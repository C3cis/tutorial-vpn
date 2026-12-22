package nuxt

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

func Handler(api http.Handler) http.Handler {
	target := &url.URL{Scheme: "http", Host: "localhost:8000"}

	front := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
			r.Out.Host = r.In.Host
		},
	}

	back := http.StripPrefix("/vpn/go", api)
	saude := http.StripPrefix("/vpn", api)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/":
			http.Redirect(w, r, "/vpn/", http.StatusFound)
		case r.URL.Path == "/vpn/healthcheck":
			saude.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, "/vpn/go/"):
			back.ServeHTTP(w, r)
		default:
			front.ServeHTTP(w, r)
		}
	})
}
