package passo

import (
	"context"
	"fmt"
	"strings"

	"github.com/C3cis/tutorial-vpn/api/s3"
)

// ConferirArquivos garante que as imagens enviadas existem no S3. Editar o endereço à mão não
// renomeia o arquivo, e o passo ficaria com uma imagem quebrada.
func ConferirArquivos(ctx context.Context, d Dados) error {
	for _, endereco := range []string{d.Imagem, d.ImagemExtra} {
		if !strings.HasPrefix(endereco, prefixoArquivo) {
			continue
		}

		existe, err := s3.Existe(ctx, strings.TrimPrefix(endereco, prefixoArquivo))
		if err != nil {
			return fmt.Errorf("erro ao conferir a imagem %s no S3: %w", endereco, err)
		}

		if !existe {
			return ErrImagemNaoEncontrada
		}
	}

	return nil
}
