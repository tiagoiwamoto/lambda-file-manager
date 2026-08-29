package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type s3Client interface {
	GetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	CopyObject(ctx context.Context, params *s3.CopyObjectInput, optFns ...func(*s3.Options)) (*s3.CopyObjectOutput, error)
}

// loadClientes carrega o arquivo CLIENTES.csv do bucket.
// Retorna ok=false quando o arquivo ainda não existe.
func loadClientes(ctx context.Context, svc s3Client, bucket string) (map[string]Cliente, bool, error) {
	obj, err := svc.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    stringPtr(clientesKey),
	})
	if err != nil {
		var nfe *types.NoSuchKey
		if errors.As(err, &nfe) {
			return make(map[string]Cliente), false, nil
		}
		return nil, false, fmt.Errorf("falha ao carregar %s: %w", clientesKey, err)
	}
	defer obj.Body.Close()

	clientes, err := parseCSV(obj.Body)
	if err != nil {
		return nil, false, err
	}
	return clientes, true, nil
}

// loadCSV carrega qualquer arquivo CSV do bucket.
func loadCSV(ctx context.Context, svc s3Client, bucket, key string) (map[string]Cliente, error) {
	obj, err := svc.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao carregar %s: %w", key, err)
	}
	defer obj.Body.Close()

	return parseCSV(obj.Body)
}

// saveClientes grava o mapa de clientes no arquivo CLIENTES.csv do bucket.
func saveClientes(ctx context.Context, svc s3Client, bucket string, clientes map[string]Cliente) error {
	data, err := clientesToCSV(clientes)
	if err != nil {
		return err
	}

	_, err = svc.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &bucket,
		Key:         stringPtr(clientesKey),
		Body:        bytes.NewReader(data),
		ContentType: stringPtr("text/csv"),
	})
	if err != nil {
		return fmt.Errorf("falha ao salvar %s: %w", clientesKey, err)
	}
	return nil
}

// copyObject faz uma cópia S3 de srcKey para dstKey no mesmo bucket.
func copyObject(ctx context.Context, svc s3Client, bucket, srcKey, dstKey string) error {
	source := fmt.Sprintf("%s/%s", url.PathEscape(bucket), url.PathEscape(srcKey))
	_, err := svc.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     &bucket,
		CopySource: &source,
		Key:        &dstKey,
	})
	return err
}

func stringPtr(s string) *string {
	return &s
}
