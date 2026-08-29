package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var (
	startLambda       func()
	loadDefaultConfig func(context.Context, ...func(*config.LoadOptions) error) (aws.Config, error)
	newS3FromConfig   func(aws.Config) s3Client
)

func init() {
	startLambda = func() { lambda.Start(handler) }
	loadDefaultConfig = config.LoadDefaultConfig
	newS3FromConfig = func(cfg aws.Config) s3Client { return s3.NewFromConfig(cfg) }
}

func main() {
	startLambda()
}

func handler(ctx context.Context, s3Event events.S3Event) error {
	cfg, err := loadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("falha ao carregar configuração AWS: %w", err)
	}

	svc := newS3FromConfig(cfg)
	expectedBucket := os.Getenv("BUCKET_NAME")

	for _, record := range s3Event.Records {
		bucket := record.S3.Bucket.Name
		key := record.S3.Object.Key

		if expectedBucket != "" && bucket != expectedBucket {
			log.Printf("bucket inesperado: %s, ignorando %s", bucket, key)
			continue
		}

		parsed := parseKey(key)
		if !parsed.Ok {
			log.Printf("arquivo ignorado: %s", key)
			continue
		}

		if parsed.Date != today() {
			log.Printf("data %s do arquivo %s não é a data atual %s, ignorando", parsed.Date, key, today())
			continue
		}

		if err := process(ctx, svc, bucket, parsed.Op, key, parsed.Date); err != nil {
			return fmt.Errorf("erro ao processar %s: %w", key, err)
		}
	}

	return nil
}
