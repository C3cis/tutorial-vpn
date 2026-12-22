package sistema

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func FindAll(ctx context.Context) ([]Resumo, error) {
	linhas, err := postgres.Vpn.Query(ctx, `
		SELECT s.chave, s.nome,
			(SELECT count(*) FROM sistema_link l WHERE l.sistema_id = s.id AND l.url IS NULL)
				+ CASE WHEN s.video_url IS NULL THEN 1 ELSE 0 END,
			p.publicado_em, s.atualizado_em
		FROM sistema s
		LEFT JOIN LATERAL (
			SELECT publicado_em FROM publicacao
			WHERE escopo = 'sistema:' || s.chave
			ORDER BY publicado_em DESC LIMIT 1
		) p ON true
		ORDER BY s.ordem`)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar os sistemas: %w", err)
	}

	resumos, err := pgx.CollectRows(linhas, func(l pgx.CollectableRow) (Resumo, error) {
		var (
			r            Resumo
			atualizadoEm time.Time
		)

		err := l.Scan(&r.Chave, &r.Nome, &r.Faltando, &r.PublicadoEm, &atualizadoEm)
		r.Pendente = pendente(atualizadoEm, r.PublicadoEm)

		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao ler os sistemas: %w", err)
	}

	if resumos == nil {
		resumos = []Resumo{}
	}

	return resumos, nil
}
