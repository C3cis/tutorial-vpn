package ovpn

import (
	"context"
	"fmt"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func inserir(ctx context.Context, a Arquivo, usuario string) (Arquivo, error) {
	err := postgres.Vpn.QueryRow(ctx, `
		INSERT INTO ovpn (nome, objeto, url, tamanho, enviado_por)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), NULLIF($4, 0), $5)
		RETURNING enviado_em`,
		a.Nome, a.Objeto, a.Url, a.Tamanho, usuario,
	).Scan(&a.EnviadoEm)
	if err != nil {
		return Arquivo{}, fmt.Errorf("erro ao registrar o arquivo .ovpn: %w", err)
	}

	if a.Url == "" {
		a.Url = rotaDownload
	}

	return a, nil
}
