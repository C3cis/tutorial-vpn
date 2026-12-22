package passo

import (
	"context"
	"errors"
	"fmt"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func localizarVariante(ctx context.Context, q postgres.Consulta, sistema, variante string) (string, string, error) {
	var sistemaId, varianteId string

	err := q.QueryRow(ctx, `
		SELECT s.id::text, v.id::text
		FROM variante v
		JOIN sistema s ON s.id = v.sistema_id
		WHERE s.chave = $1 AND v.chave = $2`, sistema, variante,
	).Scan(&sistemaId, &varianteId)
	if errors.Is(err, postgres.ErrNaoEncontrado) {
		return "", "", ErrVarianteNaoExiste
	}

	if err != nil {
		return "", "", fmt.Errorf("erro ao buscar a variante: %w", err)
	}

	return sistemaId, varianteId, nil
}
