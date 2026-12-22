package passo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func Update(ctx context.Context, id string, d Dados, usuarioId string) error {
	if !postgres.IdValido(id) {
		return ErrNaoEncontrado
	}

	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		var sistemaId string

		err := tx.QueryRow(ctx, `SELECT sistema_id::text FROM passo WHERE id = $1::uuid`, id).Scan(&sistemaId)
		if errors.Is(err, postgres.ErrNaoEncontrado) {
			return ErrNaoEncontrado
		}

		if err != nil {
			return err
		}

		etapaId, err := localizarEtapa(ctx, tx, sistemaId, d.Etapa)
		if err != nil {
			return err
		}

		args := append([]any{id, etapaId, usuarioId}, colunas(d)...)

		_, err = tx.Exec(ctx, `
			UPDATE passo
			SET etapa_id = $2::uuid, atualizado_por = $3, tipo = $4, titulo = $5, texto = $6,
				imagem_url = NULLIF($7, ''), imagem_alt = NULLIF($8, ''), imagem_extra_url = NULLIF($9, ''),
				imagem_extra_alt = NULLIF($10, ''), legenda_imagem = $11,
				comando_prompt = $12, comando_etiqueta = $13, comando_texto = $14
			WHERE id = $1::uuid`, args...)
		if err != nil {
			return err
		}

		err = salvarPartes(ctx, tx, id, d.Comando)
		if err != nil {
			return err
		}

		return tocarSistema(ctx, tx, sistemaId, usuarioId)
	})
	if errors.Is(err, ErrNaoEncontrado) || errors.Is(err, ErrEtapaDesconhecida) {
		return err
	}

	if err != nil {
		return fmt.Errorf("erro ao editar o passo: %w", err)
	}

	return nil
}
