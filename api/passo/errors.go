package passo

import "errors"

//nolint:staticcheck
var (
	ErrNaoEncontrado       = errors.New("Passo não encontrado")
	ErrVarianteNaoExiste   = errors.New("Sistema ou variante não encontrados")
	ErrTituloVazio         = errors.New("Preencha o título do passo")
	ErrTituloLongo         = errors.New("O título pode ter no máximo 200 caracteres")
	ErrHtml                = errors.New("O texto não aceita HTML; use **negrito** para destacar")
	ErrTipoInvalido        = errors.New("Escolha entre captura de tela e comando")
	ErrEtapaVazia          = errors.New("Escolha a etapa do passo")
	ErrEtapaDesconhecida   = errors.New("A etapa escolhida não existe neste sistema")
	ErrImagemInvalida      = errors.New("Envie a imagem ou use um endereço https://")
	ErrImagemSemAlt        = errors.New("Descreva a imagem no texto alternativo")
	ErrImagemFormato       = errors.New("Envie uma imagem PNG, JPG ou WebP")
	ErrImagemGrande        = errors.New("A imagem pode ter no máximo 10 MB")
	ErrImagemNaoEncontrada = errors.New("A imagem não está no servidor; envie o arquivo de novo")
	ErrPromptInvalido      = errors.New("Escolha o usuário do comando: $ comum ou # root")
	ErrEtiquetaInvalida    = errors.New("Escolha a etiqueta do comando: LEITURA ou ALTERA")
	ErrComandoVazio        = errors.New("Preencha o comando")
	ErrParteIncompleta     = errors.New("Preencha o trecho e o significado de cada parte do comando")
	ErrOrdemInvalida       = errors.New("A nova ordem precisa ter exatamente os passos desta variante")
	ErrRequisitoVazio      = errors.New("Preencha o subtítulo do sistema")
	ErrRequisitoLongo      = errors.New("O subtítulo pode ter no máximo 160 caracteres")
	ErrExtraIndisponivel   = errors.New("Este sistema não tem tutorial extra")
	ErrExtraExiste         = errors.New("O tutorial extra já existe")
	ErrRotuloLongo         = errors.New("O nome da seção pode ter no máximo 64 caracteres")
	ErrTextoLongo          = errors.New("O texto pode ter no máximo 2.000 caracteres")
)
