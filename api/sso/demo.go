// Package sso é uma versão de demonstração. A integração real com o login único da
// instituição foi retirada deste repositório; as assinaturas foram mantidas para mostrar
// como o restante da API usa a sessão.
package sso

import (
	"context"
	"errors"

	"github.com/C3cis/tutorial-vpn/api/util"
)

var errIntegracaoRemovida = errors.New("sso: integração removida da versão pública")

func AuthorizeURL(_, _ string, _ bool) string {
	return util.AppPath("/login-erro?motivo=falha")
}

func CheckSession(_ context.Context, _ string, _ []string) (Session, error) {
	return Session{}, ErrSessaoInvalida
}

func ExchangeCode(_ context.Context, _, _ string) (string, int, error) {
	return "", 0, errIntegracaoRemovida
}

func Revoke(_ context.Context, _ string) error {
	return nil
}

func LogoutURL() string {
	return util.AppPath("/")
}
