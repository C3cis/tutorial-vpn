package util_test

import (
	"testing"

	"github.com/C3cis/tutorial-vpn/api/util"
)

func TestDiferencasListaSoOQueMudou(t *testing.T) {
	t.Parallel()

	antes := map[string]any{"videoUrl": "", "links": map[string]any{"download": "https://a", "wiki": ""}}
	depois := map[string]any{
		"videoUrl": "https://youtu.be/x",
		"links":    map[string]any{"download": "https://a", "wiki": ""},
	}

	m := util.Diferencas(antes, depois)
	if len(m) != 1 || m[0].Campo != "videoUrl" || m[0].Depois != "https://youtu.be/x" {
		t.Fatalf("mudanças = %#v", m)
	}
}

func TestDiferencasEntraEmListas(t *testing.T) {
	t.Parallel()

	antes := map[string]any{"passos": []any{map[string]any{"titulo": "A"}, map[string]any{"titulo": "B"}}}
	depois := map[string]any{"passos": []any{map[string]any{"titulo": "A"}, map[string]any{"titulo": "C"}}}

	m := util.Diferencas(antes, depois)
	if len(m) != 1 || m[0].Campo != "passos[1].titulo" {
		t.Fatalf("mudanças = %#v", m)
	}
}

func TestDiferencasSemMudanca(t *testing.T) {
	t.Parallel()

	v := map[string]any{"a": 1.0}

	if m := util.Diferencas(v, v); len(m) != 0 {
		t.Fatalf("mudanças = %#v", m)
	}
}

func TestDiferencasCasaItensPeloId(t *testing.T) {
	t.Parallel()

	antes := map[string]any{"passos": []any{
		map[string]any{"id": "a", "titulo": "Importe"},
		map[string]any{"id": "b", "titulo": "Conecte"},
	}}
	depois := map[string]any{"passos": []any{
		map[string]any{"id": "b", "titulo": "Conecte agora"},
	}}

	mudancas := util.Diferencas(antes, depois)

	campos := map[string]bool{}
	for _, m := range mudancas {
		campos[m.Campo] = true
	}

	if len(mudancas) != 2 || !campos["passos[a]"] || !campos["passos[b].titulo"] {
		t.Fatalf("mudanças = %+v, queria passos[a] e passos[b].titulo", mudancas)
	}
}
