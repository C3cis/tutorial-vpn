package sistema

import (
	"context"
	"fmt"
	"strings"

	"github.com/C3cis/tutorial-vpn/api/s3"
)

// ConferirVideo garante que o vídeo enviado existe no S3. Editar o endereço à mão não renomeia o
// arquivo, e o tutorial ficaria com um vídeo quebrado.
func ConferirVideo(ctx context.Context, d Dados) error {
	if !strings.HasPrefix(d.VideoUrl, prefixoArquivo) {
		return nil
	}

	existe, err := s3.Existe(ctx, strings.TrimPrefix(d.VideoUrl, prefixoArquivo))
	if err != nil {
		return fmt.Errorf("erro ao conferir o vídeo %s no S3: %w", d.VideoUrl, err)
	}

	if !existe {
		return ErrVideoNaoEncontrado
	}

	return nil
}
