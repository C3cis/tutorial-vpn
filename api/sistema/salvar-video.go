package sistema

import (
	"bufio"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"path"
	"strings"

	"github.com/C3cis/tutorial-vpn/api/s3"
)

const tamanhoMaximoVideo = 300 << 20

// SalvarVideo envia o .mp4 para o S3 e devolve o caminho que vai no campo de vídeo do sistema.
func SalvarVideo(ctx context.Context, arquivo *multipart.FileHeader) (string, error) {
	if arquivo.Size > tamanhoMaximoVideo {
		return "", ErrVideoGrande
	}

	if strings.ToLower(path.Ext(arquivo.Filename)) != ".mp4" {
		return "", ErrVideoFormato
	}

	src, err := arquivo.Open()
	if err != nil {
		return "", fmt.Errorf("erro ao abrir o vídeo: %w", err)
	}

	inicio, _ := bufio.NewReader(src).Peek(512)
	_ = src.Close()

	if http.DetectContentType(inicio) != "video/mp4" {
		return "", ErrVideoFormato
	}

	chave, err := s3.Save(ctx, arquivo, "")
	if err != nil {
		return "", fmt.Errorf("erro ao salvar o vídeo: %w", err)
	}

	return prefixoArquivo + chave, nil
}
