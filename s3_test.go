package main

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func TestLoadClientes(t *testing.T) {
	ctx := context.Background()
	bucket := "test-bucket"

	t.Run("not found", func(t *testing.T) {
		mock := &mockS3Client{}
		clientes, exists, err := loadClientes(ctx, mock, bucket)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if exists {
			t.Fatal("expected not exists")
		}
		if len(clientes) != 0 {
			t.Fatalf("expected empty map, got %d", len(clientes))
		}
	})

	t.Run("success", func(t *testing.T) {
		csv := `cnpj;rentabilidade;persona;investimento;cartao;giro
12345678000100;alta;persona1;1000;sim;nao`
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{clientesKey: csv}),
		}
		clientes, exists, err := loadClientes(ctx, mock, bucket)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !exists {
			t.Fatal("expected exists")
		}
		if len(clientes) != 1 {
			t.Fatalf("expected 1 client, got %d", len(clientes))
		}
	})

	t.Run("get object error", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: func(_ context.Context, _ *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
				return nil, fmt.Errorf("network error")
			},
		}
		_, _, err := loadClientes(ctx, mock, bucket)
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("parse error", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{clientesKey: "invalid"}),
		}
		_, _, err := loadClientes(ctx, mock, bucket)
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestLoadCSV(t *testing.T) {
	ctx := context.Background()
	bucket := "test-bucket"

	t.Run("success", func(t *testing.T) {
		csv := `cnpj;rentabilidade;persona;investimento;cartao;giro
12345678000100;alta;persona1;1000;sim;nao`
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{"INCLUIR-2026-08-27.csv": csv}),
		}
		clientes, err := loadCSV(ctx, mock, bucket, "INCLUIR-2026-08-27.csv")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(clientes) != 1 {
			t.Fatalf("expected 1 client, got %d", len(clientes))
		}
	})

	t.Run("get object error", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: func(_ context.Context, _ *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
				return nil, fmt.Errorf("network error")
			},
		}
		_, err := loadCSV(ctx, mock, bucket, "missing.csv")
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("parse error", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{"BAD.csv": "invalid"}),
		}
		_, err := loadCSV(ctx, mock, bucket, "BAD.csv")
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestSaveClientes(t *testing.T) {
	ctx := context.Background()
	bucket := "test-bucket"

	t.Run("success", func(t *testing.T) {
		mock := &mockS3Client{}
		err := saveClientes(ctx, mock, bucket, map[string]Cliente{
			"12345678000100": {Cnpj: "12345678000100", Rentabilidade: "alta", Persona: "p1", Investimento: "100", Cartao: "sim", Giro: "nao"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(mock.putCalls) != 1 {
			t.Fatalf("expected 1 put, got %d", len(mock.putCalls))
		}
		if mock.putCalls[0].key != clientesKey {
			t.Errorf("expected key %s, got %s", clientesKey, mock.putCalls[0].key)
		}
	})

	t.Run("csv write error", func(t *testing.T) {
		saveWriter := csvNewWriter
		csvNewWriter = func(io.Writer) *csv.Writer { return csv.NewWriter(&failingWriter{errAfter: 1}) }
		defer func() { csvNewWriter = saveWriter }()

		err := saveClientes(ctx, &mockS3Client{}, bucket, map[string]Cliente{
			"12345678000100": {Cnpj: "12345678000100", Rentabilidade: "alta", Persona: "p1", Investimento: "100", Cartao: "sim", Giro: "nao"},
		})
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("put object error", func(t *testing.T) {
		mock := &mockS3Client{putObjectFunc: putAlwaysFail()}
		err := saveClientes(ctx, mock, bucket, map[string]Cliente{
			"12345678000100": {Cnpj: "12345678000100", Rentabilidade: "alta", Persona: "p1", Investimento: "100", Cartao: "sim", Giro: "nao"},
		})
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestCopyObject(t *testing.T) {
	ctx := context.Background()
	bucket := "test-bucket"

	t.Run("success", func(t *testing.T) {
		mock := &mockS3Client{}
		err := copyObject(ctx, mock, bucket, clientesKey, "CLIENTES-2026-08-27-BKP-INCLUIR.csv")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(mock.copyCalls) != 1 {
			t.Fatalf("expected 1 copy, got %d", len(mock.copyCalls))
		}
		src := fmt.Sprintf("%s/%s", bucket, clientesKey)
		if mock.copyCalls[0].copySource != src {
			t.Errorf("expected copy source %s, got %s", src, mock.copyCalls[0].copySource)
		}
	})

	t.Run("error", func(t *testing.T) {
		mock := &mockS3Client{copyObjectFunc: copyAlwaysFail()}
		err := copyObject(ctx, mock, bucket, clientesKey, "dest.csv")
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestStringPtr(t *testing.T) {
	got := stringPtr("test")
	if got == nil || *got != "test" {
		t.Fatal("stringPtr failed")
	}
}

func TestNoSuchKeyIsType(t *testing.T) {
	var err error = &types.NoSuchKey{}
	var nfe *types.NoSuchKey
	if !errors.As(err, &nfe) {
		t.Fatal("NoSuchKey should be detected")
	}
}
