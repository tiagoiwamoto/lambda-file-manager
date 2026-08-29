package main

import (
	"context"
	"fmt"
	"log"
)

// process executa a operação de carga solicitada e salva o CLIENTES.csv atualizado.
// Sempre cria o backup CLIENTES-AAAA-MM-DD-BKP.csv quando CLIENTES.csv já existe.
func process(ctx context.Context, svc s3Client, bucket string, op operation, sourceKey, fileDate string) error {
	clientes, exists, err := loadClientes(ctx, svc, bucket)
	if err != nil {
		return err
	}

	if !exists && op != opIncluir {
		return fmt.Errorf("%s não encontrado e operação %s requer base existente", clientesKey, op)
	}

	incoming, err := loadCSV(ctx, svc, bucket, sourceKey)
	if err != nil {
		return err
	}

	if exists {
		backupKey := fmt.Sprintf("CLIENTES-%s-BKP-%s.csv", fileDate, op)
		if err := copyObject(ctx, svc, bucket, clientesKey, backupKey); err != nil {
			return fmt.Errorf("falha ao criar backup %s: %w", backupKey, err)
		}
		log.Printf("backup criado: %s", backupKey)
	}

	switch op {
	case opIncluir:
		include(clientes, incoming)
	case opAlterar:
		update(clientes, incoming)
	case opRemover:
		remove(clientes, incoming)
	}

	return saveClientes(ctx, svc, bucket, clientes)
}

// include adiciona novos clientes ao mapa, ignorando cnpjs já existentes.
func include(clientes, incoming map[string]Cliente) {
	for cnpj, c := range incoming {
		if _, exists := clientes[cnpj]; exists {
			log.Printf("cnpj %s já existe, pulando inclusão", cnpj)
			continue
		}
		clientes[cnpj] = c
	}
}

// update altera clientes existentes identificados pelo cnpj.
func update(clientes, incoming map[string]Cliente) {
	for cnpj, c := range incoming {
		if _, exists := clientes[cnpj]; !exists {
			log.Printf("cnpj %s não encontrado para alteração", cnpj)
			continue
		}
		clientes[cnpj] = c
	}
}

// remove exclui do mapa todos os cnpjs presentes no arquivo de entrada.
func remove(clientes, incoming map[string]Cliente) {
	for cnpj := range incoming {
		delete(clientes, cnpj)
	}
}
