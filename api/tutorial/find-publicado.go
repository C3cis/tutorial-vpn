package tutorial

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// FindPublicado monta o tutorial público com a publicação mais recente de cada escopo.
func FindPublicado(ctx context.Context) (Tutorial, error) {
	linhas, err := postgres.Vpn.Query(ctx, `
		SELECT DISTINCT ON (escopo) escopo, conteudo
		FROM publicacao
		ORDER BY escopo, publicado_em DESC`)
	if err != nil {
		return Tutorial{}, fmt.Errorf("erro ao buscar o tutorial publicado: %w", err)
	}

	defer linhas.Close()

	t := Tutorial{Sistemas: []Sistema{}, AntesDeComecar: []string{}, ProblemasComuns: []ProblemaComum{}}
	temPaginas := false

	for linhas.Next() {
		var (
			escopo   string
			conteudo []byte
		)

		err = linhas.Scan(&escopo, &conteudo)
		if err != nil {
			return Tutorial{}, fmt.Errorf("erro ao ler o tutorial publicado: %w", err)
		}

		if escopo == "paginas" {
			temPaginas = true

			err = preencherPaginas(&t, conteudo)
		} else {
			err = acrescentarSistema(&t, conteudo)
		}

		if err != nil {
			return Tutorial{}, fmt.Errorf("erro ao ler a publicação %s: %w", escopo, err)
		}
	}

	if linhas.Err() != nil {
		return Tutorial{}, fmt.Errorf("erro ao ler o tutorial publicado: %w", linhas.Err())
	}

	if !temPaginas || len(t.Sistemas) == 0 {
		return Tutorial{}, ErrNaoPublicado
	}

	sort.SliceStable(t.Sistemas, func(i, j int) bool { return t.Sistemas[i].Ordem < t.Sistemas[j].Ordem })

	return t, nil
}

func preencherPaginas(t *Tutorial, conteudo []byte) error {
	var p Paginas

	err := json.Unmarshal(conteudo, &p)
	if err != nil {
		return err
	}

	t.AtualizadoEm = p.AtualizadoEm
	t.AntesDeComecar = p.AntesDeComecar
	t.ComoLer = p.ComoLer
	t.SalvarSenha = p.SalvarSenha
	t.ProblemasComuns = p.ProblemasComuns
	t.SobreOGuia = p.SobreOGuia

	return nil
}

func acrescentarSistema(t *Tutorial, conteudo []byte) error {
	var s Sistema

	err := json.Unmarshal(conteudo, &s)
	if err != nil {
		return err
	}

	t.Sistemas = append(t.Sistemas, s)

	return nil
}
