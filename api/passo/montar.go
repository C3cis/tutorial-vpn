package passo

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	tagHtml       = regexp.MustCompile(`</?[a-zA-Z!]`)
	imagemEnviada = regexp.MustCompile(`^/go/arquivo/[a-z0-9_-]+\.(png|jpe?g|webp)$`)
)

const prefixoArquivo = "/go/arquivo/"

// Montar limpa e valida um passo. O texto aceita só **negrito**: HTML é recusado, e a página
// pública nunca renderiza HTML vindo do banco.
func Montar(d Dados) (Dados, error) {
	m := Dados{
		Etapa:  strings.TrimSpace(d.Etapa),
		Tipo:   d.Tipo,
		Titulo: strings.TrimSpace(d.Titulo),
		Texto:  strings.TrimSpace(d.Texto),
	}

	if m.Titulo == "" {
		return Dados{}, ErrTituloVazio
	}

	if utf8.RuneCountInString(m.Titulo) > 200 {
		return Dados{}, ErrTituloLongo
	}

	if tagHtml.MatchString(m.Titulo) || tagHtml.MatchString(m.Texto) {
		return Dados{}, ErrHtml
	}

	if m.Etapa == "" {
		return Dados{}, ErrEtapaVazia
	}

	switch m.Tipo {
	case "imagem":
		return montarImagem(m, d)
	case "comando":
		return montarComando(m, d)
	}

	return Dados{}, ErrTipoInvalido
}

func montarImagem(m, d Dados) (Dados, error) {
	m.Imagem = strings.TrimSpace(d.Imagem)
	m.ImagemAlt = strings.TrimSpace(d.ImagemAlt)
	m.ImagemExtra = strings.TrimSpace(d.ImagemExtra)
	m.ImagemExtraAlt = strings.TrimSpace(d.ImagemExtraAlt)
	m.LegendaImagem = strings.TrimSpace(d.LegendaImagem)

	for _, par := range [][2]string{{m.Imagem, m.ImagemAlt}, {m.ImagemExtra, m.ImagemExtraAlt}} {
		if par[0] == "" {
			continue
		}

		if !enderecoDeImagem(par[0]) {
			return Dados{}, ErrImagemInvalida
		}

		if par[1] == "" {
			return Dados{}, ErrImagemSemAlt
		}
	}

	return m, nil
}

func montarComando(m, d Dados) (Dados, error) {
	if d.Comando == nil {
		return Dados{}, ErrComandoVazio
	}

	c := Comando{
		Prompt:   d.Comando.Prompt,
		Etiqueta: d.Comando.Etiqueta,
		Texto:    strings.TrimSpace(d.Comando.Texto),
		Partes:   []Parte{},
	}

	if c.Prompt != "$" && c.Prompt != "#" {
		return Dados{}, ErrPromptInvalido
	}

	if c.Etiqueta != "LEITURA" && c.Etiqueta != "ALTERA" {
		return Dados{}, ErrEtiquetaInvalida
	}

	if c.Texto == "" {
		return Dados{}, ErrComandoVazio
	}

	for _, p := range d.Comando.Partes {
		p.Trecho, p.Significado = strings.TrimSpace(p.Trecho), strings.TrimSpace(p.Significado)

		if p.Trecho == "" && p.Significado == "" {
			continue
		}

		if p.Trecho == "" || p.Significado == "" {
			return Dados{}, ErrParteIncompleta
		}

		c.Partes = append(c.Partes, p)
	}

	m.Comando = &c

	return m, nil
}

// enderecoDeImagem aceita uma imagem enviada pelo admin, que fica no S3 e é servida pela API em
// /go/arquivo/, ou um endereço https:// (assets do CBPF).
func enderecoDeImagem(endereco string) bool {
	if strings.HasPrefix(endereco, prefixoArquivo) {
		return imagemEnviada.MatchString(endereco)
	}

	u, err := url.Parse(endereco)

	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil
}
