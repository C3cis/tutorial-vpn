package s3

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/C3cis/tutorial-vpn/api/env"
)

var (
	ErrNotFound      = errors.New("objeto nao encontrado")
	ErrFaixaInvalida = errors.New("faixa de bytes inválida")
)

type Objeto struct {
	Body         io.ReadCloser
	ContentType  string
	Tamanho      int64
	ContentRange string
}

func Stream(ctx context.Context, objectName, faixa string) (Objeto, error) {
	if objectName == "" || strings.Contains(objectName, "/") || strings.Contains(objectName, "..") {
		return Objeto{}, ErrNotFound
	}

	input := &s3.GetObjectInput{
		Bucket: aws.String(env.C.FsBucket),
		Key:    aws.String(objectName),
	}

	if faixa != "" {
		input.Range = aws.String(faixa)
	}

	out, err := client.GetObject(ctx, input)
	if _, ok := errors.AsType[*types.NoSuchKey](err); ok {
		return Objeto{}, ErrNotFound
	}

	apiErr, ok := errors.AsType[smithy.APIError](err)
	if ok && apiErr.ErrorCode() == "InvalidRange" {
		return Objeto{}, ErrFaixaInvalida
	}

	if err != nil {
		return Objeto{}, err
	}

	objeto := Objeto{
		Body:        out.Body,
		ContentType: "application/octet-stream",
		Tamanho:     -1,
	}

	if out.ContentType != nil {
		objeto.ContentType = *out.ContentType
	}

	if out.ContentLength != nil {
		objeto.Tamanho = *out.ContentLength
	}

	if out.ContentRange != nil {
		objeto.ContentRange = *out.ContentRange
	}

	return objeto, nil
}
