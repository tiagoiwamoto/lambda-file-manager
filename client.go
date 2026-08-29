package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strings"
)

const (
	clientesKey   = "CLIENTES.csv"
	dateLayout    = "2006-01-02"
	separator     = ';'
	headerCnpj    = "cnpj"
	headerRent    = "rentabilidade"
	headerPersona = "persona"
	headerInvest  = "investimento"
	headerCartao  = "cartao"
	headerGiro    = "giro"
)

var csvNewWriter = func(w io.Writer) *csv.Writer { return csv.NewWriter(w) }

// Cliente representa uma linha do arquivo CLIENTES.csv.
type Cliente struct {
	Cnpj          string
	Rentabilidade string
	Persona       string
	Investimento  string
	Cartao        string
	Giro          string
}

// header returns the CSV header as a slice of strings.
func header() []string {
	return []string{headerCnpj, headerRent, headerPersona, headerInvest, headerCartao, headerGiro}
}

// parseCSV reads a CSV with ; separator and returns a map indexed by cnpj.
func parseCSV(r io.Reader) (map[string]Cliente, error) {
	reader := csv.NewReader(r)
	reader.Comma = separator
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("falha ao ler CSV: %w", err)
	}
	if len(records) == 0 {
		return make(map[string]Cliente), nil
	}

	idx, err := buildHeaderIndex(records[0])
	if err != nil {
		return nil, err
	}

	clientes := make(map[string]Cliente)
	for i, row := range records[1:] {
		if len(row) < len(header()) {
			return nil, fmt.Errorf("linha %d com colunas insuficientes", i+2)
		}

		c := Cliente{
			Cnpj:          strings.TrimSpace(row[idx[headerCnpj]]),
			Rentabilidade: strings.TrimSpace(row[idx[headerRent]]),
			Persona:       strings.TrimSpace(row[idx[headerPersona]]),
			Investimento:  strings.TrimSpace(row[idx[headerInvest]]),
			Cartao:        strings.TrimSpace(row[idx[headerCartao]]),
			Giro:          strings.TrimSpace(row[idx[headerGiro]]),
		}

		if c.Cnpj == "" {
			return nil, fmt.Errorf("linha %d com cnpj vazio", i+2)
		}
		clientes[c.Cnpj] = c
	}

	return clientes, nil
}

// buildHeaderIndex maps each required header to its column index.
func buildHeaderIndex(headers []string) (map[string]int, error) {
	idx := make(map[string]int)
	for i, h := range headers {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}

	for _, h := range header() {
		if _, ok := idx[h]; !ok {
			return nil, fmt.Errorf("cabeçalho obrigatório não encontrado: %s", h)
		}
	}
	return idx, nil
}

// clientesToCSV serializes the client map back to CSV with ; separator.
func clientesToCSV(clientes map[string]Cliente) ([]byte, error) {
	var cnpjs []string
	for cnpj := range clientes {
		cnpjs = append(cnpjs, cnpj)
	}
	sort.Strings(cnpjs)

	var buf bytes.Buffer
	writer := csvNewWriter(&buf)
	writer.Comma = separator

	_ = writer.Write(header())
	for _, cnpj := range cnpjs {
		c := clientes[cnpj]
		_ = writer.Write([]string{c.Cnpj, c.Rentabilidade, c.Persona, c.Investimento, c.Cartao, c.Giro})
	}
	writer.Flush()

	return buf.Bytes(), writer.Error()
}
