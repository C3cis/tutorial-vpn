package sistema

import (
	"encoding/json"
	"fmt"

	"github.com/C3cis/tutorial-vpn/api/util"
)

// Mudancas devolve o diff entre o rascunho anterior e o novo, já em JSON para o histórico,
// e quantos campos mudaram.
func Mudancas(antes Rascunho, depois Dados) ([]byte, int, error) {
	a, err := util.JsonGenerico(Editavel(DadosDoRascunho(antes)))
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao comparar o rascunho: %w", err)
	}

	d, err := util.JsonGenerico(Editavel(depois))
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao comparar o rascunho: %w", err)
	}

	mudancas := util.Diferencas(a, d)

	bruto, err := json.Marshal(mudancas)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao gravar o diff: %w", err)
	}

	return bruto, len(mudancas), nil
}
