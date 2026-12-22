package ovpn

import "time"

// rotaDownload é onde a API entrega o arquivo enviado; o front prefixa o app.baseURL.
const rotaDownload = "/go/ovpn/baixar"

// nomePadrao vale para links que não terminam no nome do arquivo.
const nomePadrao = "vpnCBPF.ovpn"

type Arquivo struct {
	Nome      string    `json:"nome"`
	Url       string    `json:"url"`
	Tamanho   int64     `json:"tamanho"`
	EnviadoEm time.Time `json:"enviadoEm"`
	Objeto    string    `json:"-"`
}
