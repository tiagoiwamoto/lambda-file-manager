package main

import (
	"fmt"
	"path"
	"strings"
	"time"
)

var validPrefixes = []string{"INCLUIR", "ALTERAR", "REMOVER"}

// operation representa as operações suportadas.
type operation string

const (
	opIncluir operation = "INCLUIR"
	opAlterar operation = "ALTERAR"
	opRemover operation = "REMOVER"
)

// parsedKey contém o resultado do parse do nome do arquivo.
type parsedKey struct {
	Op   operation
	Date string
	Ok   bool
}

// parseKey extrai a operação e a data de nomes como INCLUIR-2026-08-27.csv.
func parseKey(key string) parsedKey {
	baseName := path.Base(key)
	if !strings.HasSuffix(baseName, ".csv") {
		return parsedKey{Ok: false}
	}

	base := strings.TrimSuffix(baseName, ".csv")
	parts := strings.Split(base, "-")
	if len(parts) != 4 {
		return parsedKey{Ok: false}
	}

	prefix := operation(parts[0])
	if !isValidPrefix(prefix) {
		return parsedKey{Ok: false}
	}

	date := fmt.Sprintf("%s-%s-%s", parts[1], parts[2], parts[3])
	if _, err := time.Parse(dateLayout, date); err != nil {
		return parsedKey{Ok: false}
	}

	return parsedKey{Op: prefix, Date: date, Ok: true}
}

func isValidPrefix(p operation) bool {
	switch p {
	case opIncluir, opAlterar, opRemover:
		return true
	}
	return false
}

// today retorna a data atual no formato AAAA-MM-DD (UTC).
func today() string {
	return time.Now().UTC().Format(dateLayout)
}
