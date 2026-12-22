package passo

import (
	"context"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// salvarPartes troca todas as partes do comando pelas novas.
func salvarPartes(ctx context.Context, q postgres.Consulta, passoId string, c *Comando) error {
	_, err := q.Exec(ctx, `DELETE FROM parte_comando WHERE passo_id = $1::uuid`, passoId)
	if err != nil || c == nil {
		return err
	}

	for i, p := range c.Partes {
		_, err = q.Exec(ctx, `
			INSERT INTO parte_comando (passo_id, ordem, trecho, significado)
			VALUES ($1::uuid, $2, $3, $4)`, passoId, i+1, p.Trecho, p.Significado)
		if err != nil {
			return err
		}
	}

	return nil
}
