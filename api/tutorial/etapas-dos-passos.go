package tutorial

func etapasDosPassos(passos []Passo) []string {
	etapas := []string{}
	vistas := map[string]bool{}

	for _, p := range passos {
		if !vistas[p.Etapa] {
			vistas[p.Etapa] = true
			etapas = append(etapas, p.Etapa)
		}
	}

	return etapas
}
