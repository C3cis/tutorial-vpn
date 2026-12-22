package sistema

import (
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"
)

const tamanhoChave = 48

var (
	acentos     = regexp.MustCompile("[̀-ͯ]")
	foraDaChave = regexp.MustCompile(`[^a-z0-9]+`)
)

// chaveLink gera a chave de um link novo a partir do nome, sem repetir as que já estão em uso.
func chaveLink(rotulo string, usadas map[string]bool) string {
	base := acentos.ReplaceAllString(norm.NFD.String(strings.ToLower(rotulo)), "")
	base = strings.Trim(foraDaChave.ReplaceAllString(base, "-"), "-")

	if len(base) > tamanhoChave {
		base = strings.Trim(base[:tamanhoChave], "-")
	}

	if base == "" {
		base = "link"
	}

	chave := base
	for n := 2; usadas[chave]; n++ {
		chave = base + "-" + strconv.Itoa(n)
	}

	usadas[chave] = true

	return chave
}
