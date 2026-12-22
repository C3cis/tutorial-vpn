package util

import "encoding/json"

// JsonGenerico converte um valor Go para a forma que json.Unmarshal produz em `any`, para
// que Diferencas compare structs e mapas do mesmo jeito.
func JsonGenerico(v any) (any, error) {
	bruto, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	var generico any

	err = json.Unmarshal(bruto, &generico)

	return generico, err
}
