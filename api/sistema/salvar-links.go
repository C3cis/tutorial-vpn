package sistema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// salvarLinks deixa os links do sistema iguais à lista da tela: apaga os que saíram, atualiza
// os que já existiam e cria os novos (os sem chave), na ordem em que vieram.
func salvarLinks(ctx context.Context, tx pgx.Tx, sistemaID string, links []Link) error {
	usadas := map[string]bool{}
	mantidas := []string{}

	for _, l := range links {
		if l.Chave != "" {
			usadas[l.Chave] = true
			mantidas = append(mantidas, l.Chave)
		}
	}

	_, err := tx.Exec(ctx, `
		DELETE FROM sistema_link WHERE sistema_id = $1::uuid AND NOT (chave = ANY($2::text[]))`,
		sistemaID, mantidas)
	if err != nil {
		return fmt.Errorf("erro ao apagar os links: %w", err)
	}

	for i, l := range links {
		if l.Chave == "" {
			_, err = tx.Exec(ctx, `
				INSERT INTO sistema_link (sistema_id, chave, rotulo, url, ordem)
				VALUES ($1::uuid, $2, $3, NULLIF($4, ''), $5)`,
				sistemaID, chaveLink(l.Rotulo, usadas), l.Rotulo, l.Url, i+1)
			if err != nil {
				return fmt.Errorf("erro ao criar o link: %w", err)
			}

			continue
		}

		tag, err := tx.Exec(ctx, `
			UPDATE sistema_link SET rotulo = $3, url = NULLIF($4, ''), ordem = $5
			WHERE sistema_id = $1::uuid AND chave = $2`,
			sistemaID, l.Chave, l.Rotulo, l.Url, i+1)
		if err != nil {
			return fmt.Errorf("erro ao atualizar o link: %w", err)
		}

		if tag.RowsAffected() == 0 {
			return ErrLinkDesconhecido
		}
	}

	return nil
}
