package objectstorage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

type Objects struct{ client *s3.Client }

func Open(ctx context.Context, storage Config) (*Objects, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(storage.Region), config.WithRetryMaxAttempts(1))
	if err != nil {
		return nil, err
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(storage.Endpoint)
		o.UsePathStyle = true
	})
	return &Objects{client: client}, nil
}

func (o *Objects) Put(ctx context.Context, bucket, key, contentType string, data []byte) error {
	_, err := o.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket), Key: aws.String(key), Body: bytes.NewReader(data),
		IfNoneMatch: aws.String("*"), ContentType: aws.String(contentType),
		Metadata: map[string]string{"sha256": domain.Hash(data)},
	})
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) && apiErr.ErrorCode() == "PreconditionFailed" {
		head, headErr := o.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &bucket, Key: &key})
		if headErr != nil {
			return headErr
		}
		if head.Metadata["sha256"] != domain.Hash(data) {
			return fmt.Errorf("object_hash_conflict")
		}
		return nil
	}
	return err
}

func (o *Objects) Get(ctx context.Context, bucket, key, hash string) ([]byte, error) {
	object, err := o.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		return nil, err
	}
	defer object.Body.Close()
	const maxObject = 1 << 20
	data, err := io.ReadAll(io.LimitReader(object.Body, maxObject+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxObject || domain.Hash(data) != hash {
		return nil, errors.New("bronze_integrity_error")
	}
	return data, nil
}
