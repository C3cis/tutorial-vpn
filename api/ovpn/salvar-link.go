package ovpn

import (
	"context"
	"net/url"
	"path"
	"strings"
)

const tamanhoMaximoLink = 2048

// SalvarLink troca o arquivo oferecido por um link externo para o .ovpn.
func SalvarLink(ctx context.Context, endereco, usuario string) (Arquivo, error) {
	endereco = strings.TrimSpace(endereco)

	u, err := url.Parse(endereco)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(endereco) > tamanhoMaximoLink {
		return Arquivo{}, ErrLink
	}

	nome := path.Base(u.Path)
	if strings.ToLower(path.Ext(nome)) != ".ovpn" || !nomeValido.MatchString(nome) {
		nome = nomePadrao
	}

	return inserir(ctx, Arquivo{Nome: nome, Url: endereco}, usuario)
}
