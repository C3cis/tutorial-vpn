package sistema

import (
	"regexp"
	"slices"
	"strings"
)

//nolint:gochecknoglobals
var (
	hostsDeVideo = []string{
		"youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be",
		"vimeo.com", "www.vimeo.com", "player.vimeo.com",
	}
	hostsDeArquivo = []string{"assets.example.com", "assets.example.com"}
	videoEnviado   = regexp.MustCompile(`^/go/arquivo/[a-z0-9_-]+\.mp4$`)
)

const prefixoArquivo = "/go/arquivo/"

// VideoPermitido aceita YouTube e Vimeo, um .mp4 no servidor de arquivos do CBPF ou um .mp4
// enviado pelo admin, que fica no S3 e é servido pela própria API em /go/arquivo/.
func VideoPermitido(endereco string) bool {
	if strings.HasPrefix(endereco, prefixoArquivo) {
		return videoEnviado.MatchString(endereco)
	}

	u, ok := urlHttps(endereco)
	if !ok {
		return false
	}

	host := strings.ToLower(u.Hostname())

	if slices.Contains(hostsDeVideo, host) {
		return true
	}

	return slices.Contains(hostsDeArquivo, host) && strings.HasSuffix(strings.ToLower(u.Path), ".mp4")
}
