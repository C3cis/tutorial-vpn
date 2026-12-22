package passo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// Insert cria o passo no fim da variante e devolve o id.
func Insert(ctx context.Context, sistema, variante string, d Dados, usuarioId string) (string, error) {
	var id string

	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		sistemaId, varianteId, err := localizarVariante(ctx, tx, sistema, variante)
		if err != nil {
			return err
		}

		etapaId, err := localizarEtapa(ctx, tx, sistemaId, d.Etapa)
		if err != nil {
			return err
		}

		args := append([]any{sistemaId, varianteId, etapaId, usuarioId}, colunas(d)...)

		err = tx.QueryRow(ctx, `
			INSERT INTO passo (sistema_id, variante_id, etapa_id, atualizado_por, ordem, tipo, titulo,
				texto, imagem_url, imagem_alt, imagem_extra_url, imagem_extra_alt, legenda_imagem,
				comando_prompt, comando_etiqueta, comando_texto)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4,
				(SELECT COALESCE(max(ordem), 0) + 1 FROM passo WHERE variante_id = $2::uuid),
				$5, $6, $7, NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''), NULLIF($11, ''), $12, $13,
				$14, $15)
			RETURNING id::text`, args...,
		).Scan(&id)
		if err != nil {
			return err
		}

		err = salvarPartes(ctx, tx, id, d.Comando)
		if err != nil {
			return err
		}

		return tocarSistema(ctx, tx, sistemaId, usuarioId)
	})
	if errors.Is(err, ErrVarianteNaoExiste) || errors.Is(err, ErrEtapaDesconhecida) {
		return "", err
	}

	if err != nil {
		return "", fmt.Errorf("erro ao criar o passo: %w", err)
	}

	return id, nil
}
