package historico

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

const (
	LimitePadrao = 50
	LimiteMaximo = 200
)

func FindRecentes(ctx context.Context, limite int) ([]Item, error) {
	if limite <= 0 || limite > LimiteMaximo {
		limite = LimitePadrao
	}

	linhas, err := postgres.Vpn.Query(ctx, `
		SELECT id::text, usuario, acao, alvo, descricao, diferenca, criado_em
		FROM log_auditoria
		ORDER BY criado_em DESC
		LIMIT $1`, limite)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar o histórico: %w", err)
	}

	itens, err := pgx.CollectRows(linhas, func(l pgx.CollectableRow) (Item, error) {
		var (
			i         Item
			diferenca []byte
		)

		err := l.Scan(&i.Id, &i.Usuario, &i.Acao, &i.Alvo, &i.Descricao, &diferenca, &i.CriadoEm)
		if diferenca != nil {
			i.Diferenca = diferenca
		}

		return i, err
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao ler o histórico: %w", err)
	}

	if itens == nil {
		itens = []Item{}
	}

	return itens, nil
}
