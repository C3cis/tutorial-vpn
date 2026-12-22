package passo

import (
	"context"
	"errors"
	"fmt"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func localizarEtapa(ctx context.Context, q postgres.Consulta, sistemaId, nome string) (string, error) {
	var id string

	err := q.QueryRow(ctx, `SELECT id::text FROM etapa WHERE sistema_id = $1::uuid AND nome = $2`,
		sistemaId, nome).Scan(&id)
	if errors.Is(err, postgres.ErrNaoEncontrado) {
		return "", ErrEtapaDesconhecida
	}

	if err != nil {
		return "", fmt.Errorf("erro ao buscar a etapa: %w", err)
	}

	return id, nil
}
