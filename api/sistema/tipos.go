package sistema

import "time"

type Resumo struct {
	Chave       string     `json:"chave"`
	Nome        string     `json:"nome"`
	Faltando    int        `json:"faltando"`
	PublicadoEm *time.Time `json:"publicadoEm"`
	Pendente    bool       `json:"pendente"`
}

type Rascunho struct {
	Chave           string     `json:"chave"`
	Nome            string     `json:"nome"`
	VersaoConferida string     `json:"versaoConferida"`
	ConferidoEm     string     `json:"conferidoEm"`
	VideoUrl        string     `json:"videoUrl"`
	Links           []Link     `json:"links"`
	AtualizadoEm    time.Time  `json:"atualizadoEm"`
	AtualizadoPor   string     `json:"atualizadoPor"`
	PublicadoEm     *time.Time `json:"publicadoEm"`
	PublicadoPor    string     `json:"publicadoPor"`
	Pendente        bool       `json:"pendente"`
}

type Link struct {
	Chave  string `json:"chave"`
	Rotulo string `json:"rotulo"`
	Url    string `json:"url"`
	Dica   string `json:"dica"`
}

// Dados é o que a tela de links e vídeos pode mudar no rascunho.
type Dados struct {
	VersaoConferida string `json:"versaoConferida"`
	ConferidoEm     string `json:"conferidoEm"`
	VideoUrl        string `json:"videoUrl"`
	Links           []Link `json:"links"`
}
