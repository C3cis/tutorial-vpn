package passo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// varianteExtra é a seção opcional mostrada depois do tutorial principal (hoje, o terminal no Linux).
const varianteExtra = "terminal"

// AdicionarExtra cria o tutorial extra. Só vale para sistemas com distribuições: os de seção única
// ("padrao") são simples e não têm extra.
func AdicionarExtra(ctx context.Context, sistema, usuarioId string) error {
	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		var (
			sistemaId         string
			simples, temExtra bool
		)

		err := tx.QueryRow(ctx, `
			SELECT s.id::text,
				EXISTS (SELECT 1 FROM variante WHERE sistema_id = s.id AND chave = 'padrao'),
				EXISTS (SELECT 1 FROM variante WHERE sistema_id = s.id AND chave = $2)
			FROM sistema s WHERE s.chave = $1`, sistema, varianteExtra,
		).Scan(&sistemaId, &simples, &temExtra)
		if errors.Is(err, postgres.ErrNaoEncontrado) {
			return ErrVarianteNaoExiste
		}

		if err != nil {
			return err
		}

		if simples {
			return ErrExtraIndisponivel
		}

		if temExtra {
			return ErrExtraExiste
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO variante (sistema_id, chave, rotulo, titulo, ordem)
			SELECT $1::uuid, $2, 'Tutorial extra', 'Tutorial extra', COALESCE(max(ordem), 0) + 1
			FROM variante WHERE sistema_id = $1::uuid`, sistemaId, varianteExtra)
		if err != nil {
			return err
		}

		return tocarSistema(ctx, tx, sistemaId, usuarioId)
	})
	if errors.Is(err, ErrVarianteNaoExiste) || errors.Is(err, ErrExtraIndisponivel) || errors.Is(err, ErrExtraExiste) {
		return err
	}

	if err != nil {
		return fmt.Errorf("erro ao adicionar o tutorial extra: %w", err)
	}

	return nil
}

// ExcluirExtra apaga o tutorial extra com os passos dele (a cascata leva passos e partes).
func ExcluirExtra(ctx context.Context, sistema, usuarioId string) error {
	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		var sistemaId string

		err := tx.QueryRow(ctx, `
			DELETE FROM variante v USING sistema s
			WHERE s.id = v.sistema_id AND s.chave = $1 AND v.chave = $2
			RETURNING s.id::text`, sistema, varianteExtra,
		).Scan(&sistemaId)
		if errors.Is(err, postgres.ErrNaoEncontrado) {
			return ErrVarianteNaoExiste
		}

		if err != nil {
			return err
		}

		return tocarSistema(ctx, tx, sistemaId, usuarioId)
	})
	if errors.Is(err, ErrVarianteNaoExiste) {
		return err
	}

	if err != nil {
		return fmt.Errorf("erro ao excluir o tutorial extra: %w", err)
	}

	return nil
}
