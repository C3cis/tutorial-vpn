package tutorial

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func lerLinks(ctx context.Context, q postgres.Consulta, sistemaId string) ([]Link, error) {
	linhas, err := q.Query(ctx, `
		SELECT chave, rotulo, COALESCE(url, ''), dica
		FROM sistema_link
		WHERE sistema_id = $1::uuid
		ORDER BY ordem`, sistemaId)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar os links: %w", err)
	}

	links, err := pgx.CollectRows(linhas, func(l pgx.CollectableRow) (Link, error) {
		var link Link

		return link, l.Scan(&link.Chave, &link.Rotulo, &link.Url, &link.Dica)
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao ler os links: %w", err)
	}

	if links == nil {
		links = []Link{}
	}

	return links, nil
}
