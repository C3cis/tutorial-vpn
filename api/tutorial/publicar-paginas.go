package tutorial

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func PublicarPaginas(ctx context.Context, usuarioId string) error {
	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		p, err := montarPaginas(ctx, tx)
		if err != nil {
			return err
		}

		conteudo, err := json.Marshal(p)
		if err != nil {
			return fmt.Errorf("erro ao montar o snapshot das páginas: %w", err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO publicacao (escopo, conteudo, publicado_por)
			VALUES ('paginas', $1::jsonb, $2)`, conteudo, usuarioId)

		return err
	})
	if err != nil {
		return fmt.Errorf("erro ao publicar as páginas: %w", err)
	}

	return nil
}
