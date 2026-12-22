package passo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// Delete apaga o passo e fecha o buraco na ordem dos que vinham depois.
func Delete(ctx context.Context, id, usuarioId string) error {
	if !postgres.IdValido(id) {
		return ErrNaoEncontrado
	}

	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		var (
			sistemaId, varianteId string
			ordem                 int
		)

		err := tx.QueryRow(ctx, `
			DELETE FROM passo WHERE id = $1::uuid
			RETURNING sistema_id::text, variante_id::text, ordem`, id,
		).Scan(&sistemaId, &varianteId, &ordem)
		if errors.Is(err, postgres.ErrNaoEncontrado) {
			return ErrNaoEncontrado
		}

		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
			UPDATE passo SET ordem = ordem - 1
			WHERE variante_id = $1::uuid AND ordem > $2`, varianteId, ordem)
		if err != nil {
			return err
		}

		return tocarSistema(ctx, tx, sistemaId, usuarioId)
	})
	if errors.Is(err, ErrNaoEncontrado) {
		return err
	}

	if err != nil {
		return fmt.Errorf("erro ao excluir o passo: %w", err)
	}

	return nil
}
