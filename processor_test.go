package main

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const baseClientesCSV = `cnpj;rentabilidade;persona;investimento;cartao;giro
11111111111111;alta;p1;100;sim;nao
22222222222222;baixa;p2;200;nao;sim`

const incluirCSV = `cnpj;rentabilidade;persona;investimento;cartao;giro
33333333333333;media;p3;300;sim;sim`

const alterarCSV = `cnpj;rentabilidade;persona;investimento;cartao;giro
11111111111111;baixa;new;999;nao;nao`

const removerCSV = `cnpj;rentabilidade;persona;investimento;cartao;giro
11111111111111;x;x;x;x;x`

func TestInclude(t *testing.T) {
	clientes := map[string]Cliente{
		"11111111111111": {Cnpj: "11111111111111"},
	}
	incoming := map[string]Cliente{
		"11111111111111": {Cnpj: "11111111111111", Rentabilidade: "nova"},
		"33333333333333": {Cnpj: "33333333333333"},
	}

	include(clientes, incoming)

	if clientes["11111111111111"].Rentabilidade != "" {
		t.Fatal("include should not overwrite existing cnpj")
	}
	if _, ok := clientes["33333333333333"]; !ok {
		t.Fatal("include should add new cnpj")
	}
}

func TestUpdate(t *testing.T) {
	clientes := map[string]Cliente{
		"11111111111111": {Cnpj: "11111111111111", Rentabilidade: "alta"},
	}
	incoming := map[string]Cliente{
		"11111111111111": {Cnpj: "11111111111111", Rentabilidade: "baixa"},
		"33333333333333": {Cnpj: "33333333333333"},
	}

	update(clientes, incoming)

	if clientes["11111111111111"].Rentabilidade != "baixa" {
		t.Fatalf("update should overwrite existing, got %s", clientes["11111111111111"].Rentabilidade)
	}
	if _, ok := clientes["33333333333333"]; ok {
		t.Fatal("update should not add missing cnpj")
	}
}

func TestRemove(t *testing.T) {
	clientes := map[string]Cliente{
		"11111111111111": {Cnpj: "11111111111111"},
		"22222222222222": {Cnpj: "22222222222222"},
	}
	incoming := map[string]Cliente{
		"11111111111111": {Cnpj: "11111111111111"},
	}

	remove(clientes, incoming)

	if _, ok := clientes["11111111111111"]; ok {
		t.Fatal("remove should delete cnpj")
	}
	if _, ok := clientes["22222222222222"]; !ok {
		t.Fatal("remove should keep other cnpjs")
	}
}

func TestProcess(t *testing.T) {
	ctx := context.Background()
	bucket := "test-bucket"
	fileDate := "2026-08-27"

	t.Run("INCLUIR without existing clientes", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{
				"INCLUIR-" + fileDate + ".csv": incluirCSV,
			}),
		}
		err := process(ctx, mock, bucket, opIncluir, "INCLUIR-"+fileDate+".csv", fileDate)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(mock.putCalls) != 1 {
			t.Fatalf("expected 1 put, got %d", len(mock.putCalls))
		}
		body := string(mock.putCalls[0].body)
		if !strings.Contains(body, "33333333333333") {
			t.Errorf("expected saved client 33333333333333, got %s", body)
		}
		if len(mock.copyCalls) != 0 {
			t.Fatal("expected no backup for missing clientes")
		}
	})

	t.Run("ALTERAR with existing clientes", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{
				clientesKey:                    baseClientesCSV,
				"ALTERAR-" + fileDate + ".csv": alterarCSV,
			}),
		}
		err := process(ctx, mock, bucket, opAlterar, "ALTERAR-"+fileDate+".csv", fileDate)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(mock.copyCalls) != 1 {
			t.Fatalf("expected 1 backup, got %d", len(mock.copyCalls))
		}
		if !strings.Contains(string(mock.putCalls[0].body), "999") {
			t.Errorf("expected updated value 999 in saved clientes, got %s", string(mock.putCalls[0].body))
		}
	})

	t.Run("REMOVER", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{
				clientesKey:                   baseClientesCSV,
				"REMOVER-" + fileDate + ".csv": removerCSV,
			}),
		}
		err := process(ctx, mock, bucket, opRemover, "REMOVER-"+fileDate+".csv", fileDate)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		body := string(mock.putCalls[0].body)
		if strings.Contains(body, "11111111111111") {
			t.Errorf("expected removed cnpj 11111111111111, got %s", body)
		}
	})

	t.Run("ALTERAR without existing clientes", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{
				"ALTERAR-" + fileDate + ".csv": alterarCSV,
			}),
		}
		err := process(ctx, mock, bucket, opAlterar, "ALTERAR-"+fileDate+".csv", fileDate)
		if err == nil {
			t.Fatal("expected error because clientes does not exist")
		}
	})

	t.Run("load clientes error", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: func(_ context.Context, _ *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
				return nil, fmt.Errorf("get error")
			},
		}
		err := process(ctx, mock, bucket, opIncluir, "INCLUIR-"+fileDate+".csv", fileDate)
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("load csv error", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: func(_ context.Context, params *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
				if *params.Key == clientesKey {
					return &s3.GetObjectOutput{Body: bodyReader(baseClientesCSV)}, nil
				}
				return nil, fmt.Errorf("get error")
			},
		}
		err := process(ctx, mock, bucket, opIncluir, "INCLUIR-"+fileDate+".csv", fileDate)
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("copy error", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{
				clientesKey:                    baseClientesCSV,
				"ALTERAR-" + fileDate + ".csv": alterarCSV,
			}),
			copyObjectFunc: copyAlwaysFail(),
		}
		err := process(ctx, mock, bucket, opAlterar, "ALTERAR-"+fileDate+".csv", fileDate)
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("save error", func(t *testing.T) {
		mock := &mockS3Client{
			getObjectFunc: getByKeys(map[string]string{
				clientesKey:                    baseClientesCSV,
				"ALTERAR-" + fileDate + ".csv": alterarCSV,
			}),
			putObjectFunc: putAlwaysFail(),
		}
		err := process(ctx, mock, bucket, opAlterar, "ALTERAR-"+fileDate+".csv", fileDate)
		if err == nil {
			t.Fatal("expected error")
		}
	})
}
