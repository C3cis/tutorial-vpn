package passo

import (
	"context"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// tocarSistema marca o rascunho do sistema como alterado, para a administração saber que
// há o que publicar.
func tocarSistema(ctx context.Context, q postgres.Consulta, sistemaId, usuarioId string) error {
	_, err := q.Exec(ctx, `UPDATE sistema SET atualizado_por = $2 WHERE id = $1::uuid`, sistemaId, usuarioId)

	return err
}
