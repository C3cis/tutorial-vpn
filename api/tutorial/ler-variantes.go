package tutorial

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

func lerVariantes(ctx context.Context, q postgres.Consulta, sistemaId string) ([]Variante, error) {
	linhas, err := q.Query(ctx, `
		SELECT id::text, chave, rotulo, titulo, texto, aviso
		FROM variante
		WHERE sistema_id = $1::uuid
		ORDER BY ordem`, sistemaId)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar as variantes: %w", err)
	}

	ids := []string{}

	variantes, err := pgx.CollectRows(linhas, func(l pgx.CollectableRow) (Variante, error) {
		var (
			v  Variante
			id string
		)

		err := l.Scan(&id, &v.Chave, &v.Rotulo, &v.Titulo, &v.Texto, &v.Aviso)
		ids = append(ids, id)

		return v, err
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao ler as variantes: %w", err)
	}

	passos, err := lerPassos(ctx, q, sistemaId)
	if err != nil {
		return nil, err
	}

	notas, err := lerNotas(ctx, q, sistemaId)
	if err != nil {
		return nil, err
	}

	for i, id := range ids {
		variantes[i].Passos = passos[id]
		if variantes[i].Passos == nil {
			variantes[i].Passos = []Passo{}
		}

		variantes[i].Notas = notas[id]
		if variantes[i].Notas == nil {
			variantes[i].Notas = []Nota{}
		}

		variantes[i].Etapas = etapasDosPassos(variantes[i].Passos)
	}

	if variantes == nil {
		variantes = []Variante{}
	}

	return variantes, nil
}
