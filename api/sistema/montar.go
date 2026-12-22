package sistema

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maximoLinks   = 10
	tamanhoRotulo = 160
)

// Montar limpa e valida o que veio da tela. Campo vazio é permitido: vira NULL no banco e
// aparece como "falta" no admin.
func Montar(d Dados) (Dados, error) {
	m := Dados{
		VersaoConferida: strings.TrimSpace(d.VersaoConferida),
		ConferidoEm:     strings.TrimSpace(d.ConferidoEm),
		VideoUrl:        strings.TrimSpace(d.VideoUrl),
		Links:           []Link{},
	}

	if utf8.RuneCountInString(m.VersaoConferida) > 64 {
		return Dados{}, ErrVersaoLonga
	}

	if m.ConferidoEm != "" {
		_, err := time.Parse(time.DateOnly, m.ConferidoEm)
		if err != nil {
			return Dados{}, ErrDataInvalida
		}
	}

	if m.VideoUrl != "" && !VideoPermitido(m.VideoUrl) {
		return Dados{}, ErrVideoInvalido
	}

	if len(d.Links) > maximoLinks {
		return Dados{}, ErrLinksDemais
	}

	for _, l := range d.Links {
		link := Link{
			Chave:  strings.TrimSpace(l.Chave),
			Rotulo: strings.TrimSpace(l.Rotulo),
			Url:    strings.TrimSpace(l.Url),
		}

		if link.Rotulo == "" {
			return Dados{}, ErrRotuloVazio
		}

		if utf8.RuneCountInString(link.Rotulo) > tamanhoRotulo {
			return Dados{}, ErrRotuloLongo
		}

		if _, ok := urlHttps(link.Url); link.Url != "" && !ok {
			return Dados{}, ErrLinkInvalido
		}

		m.Links = append(m.Links, link)
	}

	return m, nil
}
