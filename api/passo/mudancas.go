package passo

import (
	"encoding/json"
	"fmt"

	"github.com/C3cis/tutorial-vpn/api/util"
)

func Mudancas(antes, depois Dados) ([]byte, int, error) {
	a, err := util.JsonGenerico(antes)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao comparar o passo: %w", err)
	}

	d, err := util.JsonGenerico(depois)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao comparar o passo: %w", err)
	}

	mudancas := util.Diferencas(a, d)

	bruto, err := json.Marshal(mudancas)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao gravar o diff: %w", err)
	}

	return bruto, len(mudancas), nil
}
