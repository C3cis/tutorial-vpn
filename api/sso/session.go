package sso

type Session struct {
	UsuarioId string
	Groups    map[string]bool // um item para cada grupo perguntado
	ExpiresIn int             // segundos até o fim da sessão: é o Max-Age do cookie
	Rotated   string          // token novo, quando o provedor renova o token
}
