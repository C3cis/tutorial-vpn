package tutorial

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func lerNotas(ctx context.Context, q postgres.Consulta, sistemaId string) (map[string][]Nota, error) {
	linhas, err := q.Query(ctx, `
		SELECT n.variante_id::text, n.tipo, n.texto
		FROM nota n
		JOIN variante v ON v.id = n.variante_id
		WHERE v.sistema_id = $1::uuid
		ORDER BY n.variante_id, n.ordem`, sistemaId)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar as notas: %w", err)
	}

	porVariante := map[string][]Nota{}

	_, err = pgx.CollectRows(linhas, func(l pgx.CollectableRow) (struct{}, error) {
		var (
			varianteId string
			n          Nota
		)

		err := l.Scan(&varianteId, &n.Tipo, &n.Texto)
		porVariante[varianteId] = append(porVariante[varianteId], n)

		return struct{}{}, err
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao ler as notas: %w", err)
	}

	return porVariante, nil
}
