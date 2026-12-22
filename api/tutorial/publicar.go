package tutorial

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// Publicar copia o rascunho do sistema para uma nova linha de publicacao. A página pública
// passa a mostrar essa versão; edições seguintes ficam só no rascunho até a próxima publicação.
func Publicar(ctx context.Context, chave, usuarioId string) (Sistema, time.Time, error) {
	var (
		s           Sistema
		publicadoEm time.Time
		erroDominio error
	)

	err := pgx.BeginFunc(ctx, postgres.Vpn, func(tx pgx.Tx) error {
		var err error

		s, err = MontarSistema(ctx, tx, chave)
		if err != nil {
			erroDominio = err

			return err
		}

		conteudo, err := json.Marshal(s)
		if err != nil {
			return fmt.Errorf("erro ao montar o snapshot: %w", err)
		}

		return tx.QueryRow(ctx, `
			INSERT INTO publicacao (escopo, conteudo, publicado_por)
			VALUES ($1, $2::jsonb, $3)
			RETURNING publicado_em`, "sistema:"+chave, conteudo, usuarioId,
		).Scan(&publicadoEm)
	})

	if erroDominio != nil {
		return Sistema{}, time.Time{}, erroDominio
	}

	if err != nil {
		return Sistema{}, time.Time{}, fmt.Errorf("erro ao publicar o sistema %s: %w", chave, err)
	}

	return s, publicadoEm, nil
}
