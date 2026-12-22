package ovpn

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func FindAtual(ctx context.Context) (Arquivo, error) {
	var a Arquivo

	err := postgres.Vpn.QueryRow(ctx, `
		SELECT nome, COALESCE(objeto, ''), COALESCE(url, $1), COALESCE(tamanho, 0), enviado_em
		FROM ovpn
		ORDER BY enviado_em DESC
		LIMIT 1`,
		rotaDownload,
	).Scan(&a.Nome, &a.Objeto, &a.Url, &a.Tamanho, &a.EnviadoEm)
	if errors.Is(err, pgx.ErrNoRows) {
		return Arquivo{}, ErrNaoEnviado
	}

	if err != nil {
		return Arquivo{}, fmt.Errorf("erro ao buscar o arquivo .ovpn: %w", err)
	}

	return a, nil
}
