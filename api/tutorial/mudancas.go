package tutorial

import (
	"encoding/json"
	"fmt"

	"github.com/C3cis/tutorial-vpn/api/util"
)

// Mudancas compara a publicação anterior com a nova. Na primeira publicação não há diff.
func Mudancas(antes, depois Sistema) ([]byte, int, error) {
	if antes.Chave == "" {
		return nil, 0, nil
	}

	a, err := util.JsonGenerico(antes)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao comparar as publicações: %w", err)
	}

	d, err := util.JsonGenerico(depois)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao comparar as publicações: %w", err)
	}

	mudancas := util.Diferencas(a, d)

	bruto, err := json.Marshal(mudancas)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao gravar o diff: %w", err)
	}

	return bruto, len(mudancas), nil
}
