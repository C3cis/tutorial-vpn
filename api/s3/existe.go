package s3

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/C3cis/tutorial-vpn/api/env"
)

func Existe(ctx context.Context, objectName string) (bool, error) {
	_, err := client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(env.C.FsBucket),
		Key:    aws.String(objectName),
	})
	if err == nil {
		return true, nil
	}

	if _, ok := errors.AsType[*types.NotFound](err); ok {
		return false, nil
	}

	apiErr, ok := errors.AsType[smithy.APIError](err)
	if ok && apiErr.ErrorCode() == "NotFound" {
		return false, nil
	}

	return false, err
}
