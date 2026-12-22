package sistema

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func FindByChave(ctx context.Context, chave string) (Rascunho, error) {
	var (
		r            Rascunho
		id           string
		publicadoPor *string
	)

	err := postgres.Vpn.QueryRow(ctx, `
		SELECT s.id::text, s.chave, s.nome, COALESCE(s.versao_conferida, ''),
			COALESCE(to_char(s.conferido_em, 'YYYY-MM-DD'), ''), COALESCE(s.video_url, ''),
			s.atualizado_em, s.atualizado_por, p.publicado_em, p.publicado_por
		FROM sistema s
		LEFT JOIN LATERAL (
			SELECT publicado_em, publicado_por FROM publicacao
			WHERE escopo = 'sistema:' || s.chave
			ORDER BY publicado_em DESC LIMIT 1
		) p ON true
		WHERE s.chave = $1`, chave,
	).Scan(&id, &r.Chave, &r.Nome, &r.VersaoConferida, &r.ConferidoEm, &r.VideoUrl,
		&r.AtualizadoEm, &r.AtualizadoPor, &r.PublicadoEm, &publicadoPor)
	if errors.Is(err, postgres.ErrNaoEncontrado) {
		return Rascunho{}, ErrNaoEncontrado
	}

	if err != nil {
		return Rascunho{}, fmt.Errorf("erro ao buscar o sistema %s: %w", chave, err)
	}

	if publicadoPor != nil {
		r.PublicadoPor = *publicadoPor
	}

	r.Pendente = pendente(r.AtualizadoEm, r.PublicadoEm)

	linhas, err := postgres.Vpn.Query(ctx, `
		SELECT chave, rotulo, COALESCE(url, ''), dica
		FROM sistema_link WHERE sistema_id = $1::uuid ORDER BY ordem`, id)
	if err != nil {
		return Rascunho{}, fmt.Errorf("erro ao buscar os links: %w", err)
	}

	r.Links, err = pgx.CollectRows(linhas, func(l pgx.CollectableRow) (Link, error) {
		var link Link

		return link, l.Scan(&link.Chave, &link.Rotulo, &link.Url, &link.Dica)
	})
	if err != nil {
		return Rascunho{}, fmt.Errorf("erro ao ler os links: %w", err)
	}

	if r.Links == nil {
		r.Links = []Link{}
	}

	return r, nil
}
