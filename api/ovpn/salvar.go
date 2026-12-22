package ovpn

import (
	"bufio"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"path"
	"regexp"
	"strings"

	"github.com/C3cis/tutorial-vpn/api/s3"
)

const tamanhoMaximo = 1 << 20

var nomeValido = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

// Salvar envia o .ovpn para o S3 e o torna o arquivo oferecido na página pública.
func Salvar(ctx context.Context, arquivo *multipart.FileHeader, usuario string) (Arquivo, error) {
	nome := path.Base(arquivo.Filename)

	if strings.ToLower(path.Ext(nome)) != ".ovpn" {
		return Arquivo{}, ErrFormato
	}

	if !nomeValido.MatchString(nome) {
		return Arquivo{}, ErrNome
	}

	if arquivo.Size <= 0 || arquivo.Size > tamanhoMaximo {
		return Arquivo{}, ErrGrande
	}

	err := conferirTexto(arquivo)
	if err != nil {
		return Arquivo{}, err
	}

	objeto, err := s3.Save(ctx, arquivo, "")
	if err != nil {
		return Arquivo{}, fmt.Errorf("erro ao salvar o arquivo .ovpn: %w", err)
	}

	nome = strings.TrimSuffix(nome, path.Ext(nome)) + ".ovpn"

	return inserir(ctx, Arquivo{Nome: nome, Tamanho: arquivo.Size, Objeto: objeto}, usuario)
}

// O .ovpn é texto puro; qualquer coisa binária com a extensão trocada fica de fora.
func conferirTexto(arquivo *multipart.FileHeader) error {
	src, err := arquivo.Open()
	if err != nil {
		return fmt.Errorf("erro ao abrir o arquivo .ovpn: %w", err)
	}

	inicio, _ := bufio.NewReader(src).Peek(512)
	_ = src.Close()

	if !strings.HasPrefix(http.DetectContentType(inicio), "text/plain") {
		return ErrFormato
	}

	return nil
}
