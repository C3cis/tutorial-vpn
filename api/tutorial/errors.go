package tutorial

import "errors"

//nolint:staticcheck
var (
	ErrNaoEncontrado = errors.New("Sistema não encontrado")
	ErrNaoPublicado  = errors.New("O tutorial ainda não foi publicado")
)
