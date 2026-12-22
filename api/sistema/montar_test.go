package sistema_test

import (
	"errors"
	"testing"

	"github.com/C3cis/tutorial-vpn/api/sistema"
)

func TestMontarAceitaCamposVazios(t *testing.T) {
	t.Parallel()

	d, err := sistema.Montar(sistema.Dados{
		Links: []sistema.Link{{Chave: "download", Rotulo: "Download", Url: "  "}},
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if d.Links[0].Url != "" {
		t.Errorf("url = %q, queria vazio", d.Links[0].Url)
	}
}

func TestMontarRecusaLinkSemHttps(t *testing.T) {
	t.Parallel()

	_, err := sistema.Montar(sistema.Dados{
		Links: []sistema.Link{{Chave: "download", Rotulo: "Download", Url: "http://openvpn.net"}},
	})
	if !errors.Is(err, sistema.ErrLinkInvalido) {
		t.Fatalf("err = %v, queria ErrLinkInvalido", err)
	}
}

func TestMontarRecusaVideoDeOutroDominio(t *testing.T) {
	t.Parallel()

	_, err := sistema.Montar(sistema.Dados{VideoUrl: "https://exemplo.com/video.mp4"})
	if !errors.Is(err, sistema.ErrVideoInvalido) {
		t.Fatalf("err = %v, queria ErrVideoInvalido", err)
	}
}

func TestMontarRecusaDataInvalida(t *testing.T) {
	t.Parallel()

	_, err := sistema.Montar(sistema.Dados{ConferidoEm: "2026-02-30"})
	if !errors.Is(err, sistema.ErrDataInvalida) {
		t.Fatalf("err = %v, queria ErrDataInvalida", err)
	}
}

func TestVideoPermitido(t *testing.T) {
	t.Parallel()

	casos := map[string]bool{
		"https://www.youtube.com/watch?v=abc":        true,
		"https://youtu.be/abc":                       true,
		"https://vimeo.com/123":                      true,
		"https://assets.example.com/videos/vpn.mp4":  true,
		"https://assets.example.com/videos/vpn.mov":  false,
		"http://www.youtube.com/watch?v=abc":         false,
		"https://youtube.com.exemplo.com/watch?v=a":  false,
		"https://user@youtube.com/watch?v=a":         false,
		"javascript:alert(1)":                        false,
		"/go/arquivo/tutorial-vpn-1733000000000.mp4": true,
		"/go/arquivo/tutorial-vpn.mov":               false,
		"/go/arquivo/../segredo.mp4":                 false,
		"/go/arquivo/pasta/video.mp4":                false,
	}

	for url, esperado := range casos {
		if sistema.VideoPermitido(url) != esperado {
			t.Errorf("VideoPermitido(%q) = %v, queria %v", url, !esperado, esperado)
		}
	}
}

func TestMontarRecusaLinkSemNome(t *testing.T) {
	t.Parallel()

	_, err := sistema.Montar(sistema.Dados{Links: []sistema.Link{{Rotulo: "  ", Url: "https://openvpn.net"}}})
	if !errors.Is(err, sistema.ErrRotuloVazio) {
		t.Fatalf("err = %v, queria ErrRotuloVazio", err)
	}
}
