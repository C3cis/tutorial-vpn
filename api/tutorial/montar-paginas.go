package tutorial

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func montarPaginas(ctx context.Context, q postgres.Consulta) (Paginas, error) {
	linhas, err := q.Query(ctx, `SELECT chave, conteudo FROM pagina`)
	if err != nil {
		return Paginas{}, fmt.Errorf("erro ao buscar as páginas: %w", err)
	}

	defer linhas.Close()

	p := Paginas{AntesDeComecar: []string{}, ProblemasComuns: []ProblemaComum{}}

	for linhas.Next() {
		var (
			chave    string
			conteudo []byte
		)

		err = linhas.Scan(&chave, &conteudo)
		if err != nil {
			return Paginas{}, fmt.Errorf("erro ao ler as páginas: %w", err)
		}

		err = decodificarPagina(&p, chave, conteudo)
		if err != nil {
			return Paginas{}, fmt.Errorf("erro ao ler a página %s: %w", chave, err)
		}
	}

	if linhas.Err() != nil {
		return Paginas{}, fmt.Errorf("erro ao ler as páginas: %w", linhas.Err())
	}

	return p, nil
}

func decodificarPagina(p *Paginas, chave string, conteudo []byte) error {
	switch chave {
	case "antes-de-comecar":
		return json.Unmarshal(conteudo, &p.AntesDeComecar)
	case "como-ler":
		return json.Unmarshal(conteudo, &p.ComoLer)
	case "salvar-senha":
		return json.Unmarshal(conteudo, &p.SalvarSenha)
	case "problemas-comuns":
		return json.Unmarshal(conteudo, &p.ProblemasComuns)
	case "sobre-o-guia":
		var sobre struct {
			Texto        string `json:"texto"`
			AtualizadoEm string `json:"atualizadoEm"`
		}

		err := json.Unmarshal(conteudo, &sobre)
		p.SobreOGuia = sobre.Texto
		p.AtualizadoEm = sobre.AtualizadoEm

		return err
	}

	return nil
}
