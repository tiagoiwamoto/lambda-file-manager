package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type mockS3Client struct {
	getObjectFunc  func(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	putObjectFunc  func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	copyObjectFunc func(ctx context.Context, params *s3.CopyObjectInput, optFns ...func(*s3.Options)) (*s3.CopyObjectOutput, error)
	putCalls       []putCall
	copyCalls      []copyCall
}

type putCall struct {
	bucket string
	key    string
	body   []byte
}

type copyCall struct {
	bucket     string
	copySource string
	key        string
}

func (m *mockS3Client) GetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	if m.getObjectFunc != nil {
		return m.getObjectFunc(ctx, params, optFns...)
	}
	return nil, &types.NoSuchKey{}
}

func (m *mockS3Client) PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	if m.putObjectFunc != nil {
		return m.putObjectFunc(ctx, params, optFns...)
	}
	body, err := io.ReadAll(params.Body)
	if err != nil {
		return nil, err
	}
	m.putCalls = append(m.putCalls, putCall{bucket: *params.Bucket, key: *params.Key, body: body})
	return &s3.PutObjectOutput{}, nil
}

func (m *mockS3Client) CopyObject(ctx context.Context, params *s3.CopyObjectInput, optFns ...func(*s3.Options)) (*s3.CopyObjectOutput, error) {
	if m.copyObjectFunc != nil {
		return m.copyObjectFunc(ctx, params, optFns...)
	}
	m.copyCalls = append(m.copyCalls, copyCall{bucket: *params.Bucket, copySource: *params.CopySource, key: *params.Key})
	return &s3.CopyObjectOutput{}, nil
}

func bodyReader(s string) io.ReadCloser {
	return io.NopCloser(strings.NewReader(s))
}

func putAlwaysFail() func(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	return func(context.Context, *s3.PutObjectInput, ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
		return nil, fmt.Errorf("put error")
	}
}

func copyAlwaysFail() func(ctx context.Context, params *s3.CopyObjectInput, optFns ...func(*s3.Options)) (*s3.CopyObjectOutput, error) {
	return func(context.Context, *s3.CopyObjectInput, ...func(*s3.Options)) (*s3.CopyObjectOutput, error) {
		return nil, fmt.Errorf("copy error")
	}
}

func getByKeys(objects map[string]string) func(context.Context, *s3.GetObjectInput, ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	return func(_ context.Context, params *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
		content, ok := objects[*params.Key]
		if !ok {
			return nil, &types.NoSuchKey{}
		}
		return &s3.GetObjectOutput{Body: bodyReader(content)}, nil
	}
}
