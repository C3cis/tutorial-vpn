package sistema

import "errors"

//nolint:staticcheck
var (
	ErrNaoEncontrado      = errors.New("Sistema não encontrado")
	ErrLinkInvalido       = errors.New("Os links precisam começar com https://")
	ErrVideoInvalido      = errors.New("Use um vídeo do YouTube, do Vimeo ou um .mp4 do CBPF, com https://")
	ErrVideoFormato       = errors.New("Envie um vídeo .mp4")
	ErrVideoGrande        = errors.New("O vídeo pode ter no máximo 300 MB")
	ErrVideoNaoEncontrado = errors.New("O vídeo não está no servidor; envie o arquivo de novo")
	ErrDataInvalida       = errors.New("A data de conferência é inválida")
	ErrVersaoLonga        = errors.New("A versão conferida pode ter no máximo 64 caracteres")
	ErrLinkDesconhecido   = errors.New("Um dos links não pertence a este sistema")
	ErrRotuloVazio        = errors.New("Dê um nome a cada link")
	ErrRotuloLongo        = errors.New("O nome do link pode ter no máximo 160 caracteres")
	ErrLinksDemais        = errors.New("Use no máximo 10 links")
)
