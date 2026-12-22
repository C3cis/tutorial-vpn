package passo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// FindById devolve o passo e a chave do sistema dele.
func FindById(ctx context.Context, id string) (Passo, string, error) {
	if !postgres.IdValido(id) {
		return Passo{}, "", ErrNaoEncontrado
	}

	var (
		p                         Passo
		sistema                   string
		prompt, etiqueta, comando string
	)

	err := postgres.Vpn.QueryRow(ctx, `
		SELECT p.id::text, s.chave, e.nome, p.tipo, p.titulo, p.texto, COALESCE(p.imagem_url, ''),
			COALESCE(p.imagem_alt, ''), COALESCE(p.imagem_extra_url, ''), COALESCE(p.imagem_extra_alt, ''),
			p.legenda_imagem, COALESCE(p.comando_prompt, ''),
			COALESCE(p.comando_etiqueta, ''), COALESCE(p.comando_texto, '')
		FROM passo p
		JOIN sistema s ON s.id = p.sistema_id
		JOIN etapa e ON e.id = p.etapa_id
		WHERE p.id = $1::uuid`, id,
	).Scan(&p.Id, &sistema, &p.Etapa, &p.Tipo, &p.Titulo, &p.Texto, &p.Imagem, &p.ImagemAlt,
		&p.ImagemExtra, &p.ImagemExtraAlt, &p.LegendaImagem, &prompt,
		&etiqueta, &comando)
	if errors.Is(err, postgres.ErrNaoEncontrado) {
		return Passo{}, "", ErrNaoEncontrado
	}

	if err != nil {
		return Passo{}, "", fmt.Errorf("erro ao buscar o passo: %w", err)
	}

	if p.Tipo == "comando" {
		p.Comando = &Comando{Prompt: prompt, Etiqueta: etiqueta, Texto: comando, Partes: []Parte{}}

		linhas, err := postgres.Vpn.Query(ctx, `
			SELECT trecho, significado FROM parte_comando WHERE passo_id = $1::uuid ORDER BY ordem`, id)
		if err != nil {
			return Passo{}, "", fmt.Errorf("erro ao buscar as partes do comando: %w", err)
		}

		p.Comando.Partes, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Parte])
		if err != nil {
			return Passo{}, "", fmt.Errorf("erro ao ler as partes do comando: %w", err)
		}

		if p.Comando.Partes == nil {
			p.Comando.Partes = []Parte{}
		}
	}

	return p, sistema, nil
}
