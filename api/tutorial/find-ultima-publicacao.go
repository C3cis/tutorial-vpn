package tutorial

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/C3cis/tutorial-vpn/api/postgres"
)

// FindUltimaPublicacao devolve o snapshot publicado mais recente do sistema, ou um Sistema
// vazio se ele nunca foi publicado.
func FindUltimaPublicacao(ctx context.Context, chave string) (Sistema, error) {
	var conteudo []byte

	err := postgres.Vpn.QueryRow(ctx, `
		SELECT conteudo
		FROM publicacao
		WHERE escopo = $1
		ORDER BY publicado_em DESC
		LIMIT 1`, "sistema:"+chave,
	).Scan(&conteudo)
	if errors.Is(err, postgres.ErrNaoEncontrado) {
		return Sistema{}, nil
	}

	if err != nil {
		return Sistema{}, fmt.Errorf("erro ao buscar a última publicação: %w", err)
	}

	var s Sistema

	err = json.Unmarshal(conteudo, &s)
	if err != nil {
		return Sistema{}, fmt.Errorf("erro ao ler a última publicação: %w", err)
	}

	return s, nil
}
