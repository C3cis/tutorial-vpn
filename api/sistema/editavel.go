package sistema

// Editavel reduz o rascunho aos campos que a tela muda, no formato usado no histórico.
func Editavel(d Dados) map[string]any {
	links := map[string]any{}
	for _, l := range d.Links {
		links[l.Rotulo] = l.Url
	}

	return map[string]any{
		"versaoConferida": d.VersaoConferida,
		"conferidoEm":     d.ConferidoEm,
		"videoUrl":        d.VideoUrl,
		"links":           links,
	}
}
