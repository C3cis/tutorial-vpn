package tutorial

import (
	"context"
	"errors"
	"fmt"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// MontarSistema lê o rascunho inteiro de um sistema no formato que a página pública usa.
// Recebe a Consulta para rodar dentro da transação da publicação.
func MontarSistema(ctx context.Context, q postgres.Consulta, chave string) (Sistema, error) {
	var (
		s  Sistema
		id string
	)

	err := q.QueryRow(ctx, `
		SELECT id::text, chave, ordem, nome, requisito, app, COALESCE(versao_conferida, ''),
			COALESCE(to_char(conferido_em, 'YYYY-MM-DD'), ''), introducao,
			COALESCE(video_url, '')
		FROM sistema
		WHERE chave = $1`, chave,
	).Scan(&id, &s.Chave, &s.Ordem, &s.Nome, &s.Requisito, &s.App, &s.VersaoConferida,
		&s.DataVersao, &s.Introducao, &s.Video.Url)
	if errors.Is(err, postgres.ErrNaoEncontrado) {
		return Sistema{}, ErrNaoEncontrado
	}

	if err != nil {
		return Sistema{}, fmt.Errorf("erro ao buscar o sistema %s: %w", chave, err)
	}

	s.Links, err = lerLinks(ctx, q, id)
	if err != nil {
		return Sistema{}, err
	}

	s.Variantes, err = lerVariantes(ctx, q, id)
	if err != nil {
		return Sistema{}, err
	}

	return s, nil
}
