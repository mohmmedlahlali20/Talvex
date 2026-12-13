package objectstorage

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Config struct {
	Endpoint string
	Region   string
}

func Check(ctx context.Context, storage Config) error {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(storage.Region))
	if err != nil {
		return err
	}
	client := s3.NewFromConfig(cfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(storage.Endpoint)
		options.UsePathStyle = true
	})
	for _, bucket := range []string{"market-bronze", "market-silver", "market-gold"} {
		if _, err := client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(bucket)}); err != nil {
			return err
		}
	}

	return nil
}
