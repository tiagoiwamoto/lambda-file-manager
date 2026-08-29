package main

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestMainFunc(t *testing.T) {
	called := false
	startLambda = func() { called = true }
	main()
	if !called {
		t.Fatal("startLambda was not called")
	}
}

func TestHandler(t *testing.T) {
	ctx := context.Background()

	t.Run("config error", func(t *testing.T) {
		save := loadDefaultConfig
		loadDefaultConfig = func(context.Context, ...func(*config.LoadOptions) error) (aws.Config, error) {
			return aws.Config{}, fmt.Errorf("config error")
		}
		defer func() { loadDefaultConfig = save }()

		err := handler(ctx, events.S3Event{})
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("empty event", func(t *testing.T) {
		setupHandler(t, &mockS3Client{}, "")
		err := handler(ctx, events.S3Event{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("bucket mismatch", func(t *testing.T) {
		setupHandler(t, &mockS3Client{}, "expected-bucket")
		err := handler(ctx, events.S3Event{Records: []events.S3EventRecord{
			{EventName: "ObjectCreated:Put", S3: events.S3Entity{
				Bucket: events.S3Bucket{Name: "other-bucket"},
				Object: events.S3Object{Key: "INCLUIR-" + today() + ".csv"},
			}},
		}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("invalid key", func(t *testing.T) {
		setupHandler(t, &mockS3Client{}, "")
		err := handler(ctx, events.S3Event{Records: []events.S3EventRecord{
			{EventName: "ObjectCreated:Put", S3: events.S3Entity{
				Bucket: events.S3Bucket{Name: "test-bucket"},
				Object: events.S3Object{Key: "invalid.txt"},
			}},
		}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("different date", func(t *testing.T) {
		setupHandler(t, &mockS3Client{}, "")
		err := handler(ctx, events.S3Event{Records: []events.S3EventRecord{
			{EventName: "ObjectCreated:Put", S3: events.S3Entity{
				Bucket: events.S3Bucket{Name: "test-bucket"},
				Object: events.S3Object{Key: "INCLUIR-1999-01-01.csv"},
			}},
		}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("process success", func(t *testing.T) {
		csv := `cnpj;rentabilidade;persona;investimento;cartao;giro
12345678000100;alta;p1;100;sim;nao`
		date := today()
		key := "INCLUIR-" + date + ".csv"
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{key: csv}),
		}
		setupHandler(t, mock, "")
		err := handler(ctx, events.S3Event{Records: []events.S3EventRecord{
			{EventName: "ObjectCreated:Put", S3: events.S3Entity{
				Bucket: events.S3Bucket{Name: "test-bucket"},
				Object: events.S3Object{Key: key},
			}},
		}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(mock.putCalls) != 1 {
			t.Fatalf("expected 1 put, got %d", len(mock.putCalls))
		}
	})

	t.Run("process error", func(t *testing.T) {
		date := today()
		key := "INCLUIR-" + date + ".csv"
		mock := &mockS3Client{
			getObjectFunc: func(_ context.Context, _ *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
				return nil, fmt.Errorf("get error")
			},
		}
		setupHandler(t, mock, "")
		err := handler(ctx, events.S3Event{Records: []events.S3EventRecord{
			{EventName: "ObjectCreated:Put", S3: events.S3Entity{
				Bucket: events.S3Bucket{Name: "test-bucket"},
				Object: events.S3Object{Key: key},
			}},
		}})
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("bucket env not set", func(t *testing.T) {
		date := today()
		key := "INCLUIR-" + date + ".csv"
		csv := `cnpj;rentabilidade;persona;investimento;cartao;giro
12345678000100;alta;p1;100;sim;nao`
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{key: csv}),
		}
		setupHandler(t, mock, "")
		err := handler(ctx, events.S3Event{Records: []events.S3EventRecord{
			{EventName: "ObjectCreated:Put", S3: events.S3Entity{
				Bucket: events.S3Bucket{Name: "any-bucket"},
				Object: events.S3Object{Key: key},
			}},
		}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func setupHandler(t *testing.T, mock *mockS3Client, envBucket string) {
	t.Helper()
	saveLoad := loadDefaultConfig
	saveNew := newS3FromConfig
	saveEnv := os.Getenv("BUCKET_NAME")

	loadDefaultConfig = func(context.Context, ...func(*config.LoadOptions) error) (aws.Config, error) {
		return aws.Config{}, nil
	}
	newS3FromConfig = func(aws.Config) s3Client { return mock }
	if err := os.Setenv("BUCKET_NAME", envBucket); err != nil {
		t.Fatalf("setenv: %v", err)
	}

	t.Cleanup(func() {
		loadDefaultConfig = saveLoad
		newS3FromConfig = saveNew
		if err := os.Setenv("BUCKET_NAME", saveEnv); err != nil {
			t.Fatalf("setenv cleanup: %v", err)
		}
	})
}
