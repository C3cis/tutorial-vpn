package tutorial

type Tutorial struct {
	AtualizadoEm    string          `json:"atualizadoEm"`
	AntesDeComecar  []string        `json:"antesDeComecar"`
	ComoLer         string          `json:"comoLer"`
	Sistemas        []Sistema       `json:"sistemas"`
	SalvarSenha     SalvarSenha     `json:"salvarSenha"`
	ProblemasComuns []ProblemaComum `json:"problemasComuns"`
	SobreOGuia      string          `json:"sobreOGuia"`
}

type Paginas struct {
	AtualizadoEm    string          `json:"atualizadoEm"`
	AntesDeComecar  []string        `json:"antesDeComecar"`
	ComoLer         string          `json:"comoLer"`
	SalvarSenha     SalvarSenha     `json:"salvarSenha"`
	ProblemasComuns []ProblemaComum `json:"problemasComuns"`
	SobreOGuia      string          `json:"sobreOGuia"`
}

type Sistema struct {
	Chave           string     `json:"chave"`
	Ordem           int        `json:"ordem"`
	Nome            string     `json:"nome"`
	Requisito       string     `json:"requisito"`
	App             string     `json:"app"`
	VersaoConferida string     `json:"versaoConferida"`
	DataVersao      string     `json:"dataVersao"`
	Introducao      string     `json:"introducao"`
	Links           []Link     `json:"links"`
	Video           Video      `json:"video"`
	Variantes       []Variante `json:"variantes"`
}

type Link struct {
	Chave  string `json:"chave"`
	Rotulo string `json:"rotulo"`
	Url    string `json:"url"`
	Dica   string `json:"dica"`
}

type Video struct {
	Url string `json:"url"`
}

type Variante struct {
	Chave  string   `json:"chave"`
	Rotulo string   `json:"rotulo"`
	Titulo string   `json:"titulo"`
	Texto  string   `json:"texto"`
	Aviso  string   `json:"aviso"`
	Etapas []string `json:"etapas"`
	Passos []Passo  `json:"passos"`
	Notas  []Nota   `json:"notas"`
}

type Passo struct {
	Id            string   `json:"id"`
	Etapa         string   `json:"etapa"`
	Tipo          string   `json:"tipo"`
	Titulo        string   `json:"titulo"`
	Texto         string   `json:"texto"`
	Imagem        string   `json:"imagem"`
	ImagemAlt     string   `json:"imagemAlt"`
	ImagemExtra   string   `json:"imagemExtra"`
	LegendaImagem string   `json:"legendaImagem"`
	Comando       *Comando `json:"comando"`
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

type Nota struct {
	Tipo  string `json:"tipo"`
	Texto string `json:"texto"`
}

type SalvarSenha struct {
	Titulo string             `json:"titulo"`
	Texto  string             `json:"texto"`
	Aviso  string             `json:"aviso"`
	Rodape string             `json:"rodape"`
	Passos []PassoSalvarSenha `json:"passos"`
}

type PassoSalvarSenha struct {
	Texto  string `json:"texto"`
	Imagem string `json:"imagem"`
}

type ProblemaComum struct {
	Pergunta string `json:"pergunta"`
	Resposta string `json:"resposta"`
}
