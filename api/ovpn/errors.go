package ovpn

import "errors"

//nolint:staticcheck
var (
	ErrNaoEnviado = errors.New("O arquivo .ovpn ainda não foi enviado")
	ErrFormato    = errors.New("Envie um arquivo .ovpn")
	ErrGrande     = errors.New("O arquivo .ovpn pode ter no máximo 1 MB")
	ErrNome       = errors.New("Use só letras, números, ponto, hífen e sublinhado no nome do arquivo")
	ErrLink       = errors.New("O link precisa começar com https://")
)
