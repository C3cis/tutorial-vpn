//nolint:gochecknoglobals
package env

import (
	"os"
)

type EnvConfig struct {
	Production      bool
	SiteUrl         string
	PostgresUrl     string
	FsUser          string
	FsPassword      string
	FsBucket        string
	SsoClientID     string
	SsoClientSecret string
	GoSentryDsn     string
	Caddy           bool
	DevUrl          string
	DevKey          string
	DevCert         string
}

var C *EnvConfig

func Load() {
	C = &EnvConfig{
		Production:      os.Getenv("NUXT_PUBLIC_PRODUCTION") == "true",
		SiteUrl:         os.Getenv("NUXT_PUBLIC_SITE_URL"),
		PostgresUrl:     os.Getenv("POSTGRES_URL"),
		FsUser:          os.Getenv("FS_USERNAME"),
		FsPassword:      os.Getenv("FS_PASSWORD"),
		FsBucket:        os.Getenv("FS_BUCKET"),
		SsoClientID:     os.Getenv("SSO_CLIENT_ID"),
		SsoClientSecret: os.Getenv("SSO_CLIENT_SECRET"),
		GoSentryDsn:     os.Getenv("GO_SENTRY_DSN"),
		Caddy:           os.Getenv("CADDY") == "true",
		DevUrl:          os.Getenv("DEV_URL"),
		DevKey:          os.Getenv("DEV_KEY"),
		DevCert:         os.Getenv("DEV_CERT"),
	}
}
