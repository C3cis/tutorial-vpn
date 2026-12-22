package sistema

import "slices"

func DadosDoRascunho(r Rascunho) Dados {
	return Dados{
		VersaoConferida: r.VersaoConferida,
		ConferidoEm:     r.ConferidoEm,
		VideoUrl:        r.VideoUrl,
		Links:           slices.Clone(r.Links),
	}
}
