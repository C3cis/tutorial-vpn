package passo

import (
	"bufio"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/C3cis/tutorial-vpn/api/s3"
)

const tamanhoMaximoImagem = 10 << 20

//nolint:gochecknoglobals
var (
	extensoesDeImagem = []string{".png", ".jpg", ".jpeg", ".webp"}
	tiposDeImagem     = []string{"image/png", "image/jpeg", "image/webp"}
)

// SalvarImagem envia a captura para o S3 e devolve o caminho que vai no campo de imagem do passo.
func SalvarImagem(ctx context.Context, arquivo *multipart.FileHeader) (string, error) {
	if arquivo.Size > tamanhoMaximoImagem {
		return "", ErrImagemGrande
	}

	if !slices.Contains(extensoesDeImagem, strings.ToLower(path.Ext(arquivo.Filename))) {
		return "", ErrImagemFormato
	}

	src, err := arquivo.Open()
	if err != nil {
		return "", fmt.Errorf("erro ao abrir a imagem: %w", err)
	}

	inicio, _ := bufio.NewReader(src).Peek(512)
	_ = src.Close()

	if !slices.Contains(tiposDeImagem, http.DetectContentType(inicio)) {
		return "", ErrImagemFormato
	}

	chave, err := s3.Save(ctx, arquivo, "")
	if err != nil {
		return "", fmt.Errorf("erro ao salvar a imagem: %w", err)
	}

	return prefixoArquivo + chave, nil
}
