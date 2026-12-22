package util

import (
	"fmt"
	"reflect"
	"sort"
)

type Mudanca struct {
	Campo  string `json:"campo"`
	Antes  any    `json:"antes"`
	Depois any    `json:"depois"`
}

// Diferencas compara dois valores já em forma de JSON genérico (map, slice, escalar) e lista
// o que mudou, com o caminho do campo ("links.download", "variantes[2].titulo").
func Diferencas(antes, depois any) []Mudanca {
	mudancas := []Mudanca{}
	comparar("", antes, depois, &mudancas)

	return mudancas
}

func comparar(caminho string, antes, depois any, mudancas *[]Mudanca) {
	ma, okA := antes.(map[string]any)
	md, okD := depois.(map[string]any)

	if okA && okD {
		chaves := map[string]bool{}
		for k := range ma {
			chaves[k] = true
		}

		for k := range md {
			chaves[k] = true
		}

		ordenadas := make([]string, 0, len(chaves))
		for k := range chaves {
			ordenadas = append(ordenadas, k)
		}

		sort.Strings(ordenadas)

		for _, k := range ordenadas {
			comparar(juntar(caminho, k), ma[k], md[k], mudancas)
		}

		return
	}

	la, okA := antes.([]any)
	ld, okD := depois.([]any)

	if okA && okD && compararPorChave(caminho, la, ld, mudancas) {
		return
	}

	if okA && okD && len(la) == len(ld) {
		for i := range la {
			comparar(fmt.Sprintf("%s[%d]", caminho, i), la[i], ld[i], mudancas)
		}

		return
	}

	if !reflect.DeepEqual(antes, depois) {
		*mudancas = append(*mudancas, Mudanca{Campo: caminho, Antes: antes, Depois: depois})
	}
}

func juntar(caminho, chave string) string {
	if caminho == "" {
		return chave
	}

	return caminho + "." + chave
}

// compararPorChave casa os itens de listas de objetos pelo "id" ou pela "chave": incluir, tirar
// ou reordenar um item vira uma mudança só dele ("passos[<id>]"), e não da lista inteira.
func compararPorChave(caminho string, antes, depois []any, mudancas *[]Mudanca) bool {
	porChaveA, ordemA, okA := indexar(antes)
	porChaveD, ordemD, okD := indexar(depois)

	if !okA || !okD || len(antes)+len(depois) == 0 {
		return false
	}

	vistas := map[string]bool{}

	for _, k := range append(ordemD, ordemA...) {
		if vistas[k] {
			continue
		}

		vistas[k] = true

		comparar(fmt.Sprintf("%s[%s]", caminho, k), porChaveA[k], porChaveD[k], mudancas)
	}

	return true
}

func indexar(lista []any) (map[string]any, []string, bool) {
	porChave := map[string]any{}
	ordem := make([]string, 0, len(lista))

	for _, item := range lista {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, nil, false
		}

		chave, _ := m["id"].(string)
		if chave == "" {
			chave, _ = m["chave"].(string)
		}

		if chave == "" || porChave[chave] != nil {
			return nil, nil, false
		}

		porChave[chave] = item
		ordem = append(ordem, chave)
	}

	return porChave, ordem, true
}
