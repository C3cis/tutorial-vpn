package sistema

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// SalvarRascunho grava os links, a versão e o vídeo. Não mexe no que está publicado.
func SalvarRascunho(ctx context.Context, chave string, d Dados, usuarioId string) error {
	var erroDominio error

	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		var id string

		err := tx.QueryRow(ctx, `
			UPDATE sistema
			SET versao_conferida = NULLIF($2, ''), conferido_em = NULLIF($3, '')::date,
				video_url = NULLIF($4, ''), atualizado_por = $5
			WHERE chave = $1
			RETURNING id::text`,
			chave, d.VersaoConferida, d.ConferidoEm, d.VideoUrl, usuarioId,
		).Scan(&id)
		if errors.Is(err, postgres.ErrNaoEncontrado) {
			erroDominio = ErrNaoEncontrado

			return erroDominio
		}

		if err != nil {
			return err
		}

		err = salvarLinks(ctx, tx, id, d.Links)
		if errors.Is(err, ErrLinkDesconhecido) {
			erroDominio = err
		}

		return err
	})

	if erroDominio != nil {
		return erroDominio
	}

	if err != nil {
		return fmt.Errorf("erro ao salvar o rascunho do sistema %s: %w", chave, err)
	}

	return nil
}
