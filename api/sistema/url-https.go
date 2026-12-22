package sistema

import "net/url"

func urlHttps(endereco string) (*url.URL, bool) {
	u, err := url.Parse(endereco)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return nil, false
	}

	return u, true
}
