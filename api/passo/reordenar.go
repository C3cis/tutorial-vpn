package passo

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// Reordenar grava a nova ordem dos passos da variante numa transação só; a restrição de ordem
// única é conferida no commit, então a troca não colide no meio.
func Reordenar(ctx context.Context, sistema, variante string, ids []string, usuarioId string) error {
	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		sistemaId, varianteId, err := localizarVariante(ctx, tx, sistema, variante)
		if err != nil {
			return err
		}

		linhas, err := tx.Query(ctx, `SELECT id::text FROM passo WHERE variante_id = $1::uuid`, varianteId)
		if err != nil {
			return err
		}

		atuais, err := pgx.CollectRows(linhas, pgx.RowTo[string])
		if err != nil {
			return err
		}

		if !mesmoConjunto(atuais, ids) {
			return ErrOrdemInvalida
		}

		_, err = tx.Exec(ctx, `
			UPDATE passo SET ordem = nova.n
			FROM unnest($1::uuid[]) WITH ORDINALITY AS nova(id, n)
			WHERE passo.id = nova.id AND passo.variante_id = $2::uuid`, ids, varianteId)
		if err != nil {
			return err
		}

		return tocarSistema(ctx, tx, sistemaId, usuarioId)
	})
	if errors.Is(err, ErrVarianteNaoExiste) || errors.Is(err, ErrOrdemInvalida) {
		return err
	}

	if err != nil {
		return fmt.Errorf("erro ao reordenar os passos: %w", err)
	}

	return nil
}

func mesmoConjunto(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	x, y := slices.Clone(a), slices.Clone(b)
	slices.Sort(x)
	slices.Sort(y)

	return slices.Equal(x, y) && len(slices.Compact(y)) == len(b)
}
