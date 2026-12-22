package historico

import (
	"encoding/json"
	"time"
)

type Item struct {
	Id        string          `json:"id"`
	Usuario   string          `json:"usuario"`
	Acao      string          `json:"acao"`
	Alvo      string          `json:"alvo"`
	Descricao string          `json:"descricao"`
	Diferenca json.RawMessage `json:"diferenca"`
	CriadoEm  time.Time       `json:"criadoEm"`
}
