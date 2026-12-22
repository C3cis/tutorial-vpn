package passo

import "time"

type Editor struct {
	Sistema     string     `json:"sistema"`
	Nome        string     `json:"nome"`
	Requisito   string     `json:"requisito"`
	Introducao  string     `json:"introducao"`
	Variante    string     `json:"variante"`
	Variantes   []Variante `json:"variantes"`
	Etapas      []string   `json:"etapas"`
	Passos      []Passo    `json:"passos"`
	PublicadoEm *time.Time `json:"publicadoEm"`
	Pendente    bool       `json:"pendente"`
}

type Variante struct {
	Chave  string `json:"chave"`
	Rotulo string `json:"rotulo"`
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
	Aviso  string `json:"aviso"`
}

// DadosVariante é o que a administração muda nos textos: o subtítulo e a abertura do sistema e,
// da seção aberta, o nome da aba, o título e o texto (tutorial independente) e o aviso opcional.
type DadosVariante struct {
	Requisito  string `json:"requisito"`
	Introducao string `json:"introducao"`
	Rotulo     string `json:"rotulo"`
	Titulo     string `json:"titulo"`
	Texto      string `json:"texto"`
	Aviso      string `json:"aviso"`
}

type Passo struct {
	Dados

	Id string `json:"id"`
}

// Dados é o conteúdo editável de um passo.
type Dados struct {
	Etapa          string   `json:"etapa"`
	Tipo           string   `json:"tipo"`
	Titulo         string   `json:"titulo"`
	Texto          string   `json:"texto"`
	Imagem         string   `json:"imagem"`
	ImagemAlt      string   `json:"imagemAlt"`
	ImagemExtra    string   `json:"imagemExtra"`
	ImagemExtraAlt string   `json:"imagemExtraAlt"`
	LegendaImagem  string   `json:"legendaImagem"`
	Comando        *Comando `json:"comando"`
}

type Comando struct {
	Prompt   string  `json:"prompt"`
	Etiqueta string  `json:"etiqueta"`
	Texto    string  `json:"texto"`
	Partes   []Parte `json:"partes"`
}

type Parte struct {
	Trecho      string `json:"trecho"`
	Significado string `json:"significado"`
}
