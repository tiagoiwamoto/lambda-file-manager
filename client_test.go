package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"testing"
)

type errReader struct {
	err error
}

func (e *errReader) Read(p []byte) (int, error) {
	return 0, e.err
}

func TestHeader(t *testing.T) {
	got := header()
	want := []string{"cnpj", "rentabilidade", "persona", "investimento", "cartao", "giro"}
	if len(got) != len(want) {
		t.Fatalf("header() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("header()[%d] = %s, want %s", i, got[i], want[i])
		}
	}
}

func TestBuildHeaderIndex(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		idx, err := buildHeaderIndex([]string{"cnpj", "rentabilidade", "persona", "investimento", "cartao", "giro"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, h := range header() {
			if _, ok := idx[h]; !ok {
				t.Errorf("missing header %s", h)
			}
		}
	})

	t.Run("missing header", func(t *testing.T) {
		_, err := buildHeaderIndex([]string{"cnpj", "rentabilidade"})
		if err == nil {
			t.Fatal("expected error for missing headers")
		}
	})
}

func TestParseCSV(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		csv := `cnpj;rentabilidade;persona;investimento;cartao;giro
12345678000100;alta;persona1;1000;sim;nao
98765432054321;baixa;persona2;500;nao;sim`

		clientes, err := parseCSV(strings.NewReader(csv))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(clientes) != 2 {
			t.Fatalf("expected 2 clients, got %d", len(clientes))
		}
		if _, ok := clientes["12345678000100"]; !ok {
			t.Error("expected cnpj 12345678000100")
		}
	})

	t.Run("empty", func(t *testing.T) {
		clientes, err := parseCSV(strings.NewReader(""))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(clientes) != 0 {
			t.Fatalf("expected empty map, got %d", len(clientes))
		}
	})

	t.Run("read error", func(t *testing.T) {
		r := &errReader{err: fmt.Errorf("read fail")}
		_, err := parseCSV(r)
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("missing header", func(t *testing.T) {
		csv := `col1;col2;col3;col4;col5;col6
12345678000100;a;b;c;d;e`
		_, err := parseCSV(strings.NewReader(csv))
		if err == nil {
			t.Fatal("expected error for missing headers")
		}
	})

	t.Run("insufficient columns", func(t *testing.T) {
		csv := `cnpj;rentabilidade;persona;investimento;cartao;giro
12345678000100;alta`
		_, err := parseCSV(strings.NewReader(csv))
		if err == nil {
			t.Fatal("expected error for insufficient columns")
		}
	})

	t.Run("empty cnpj", func(t *testing.T) {
		csv := `cnpj;rentabilidade;persona;investimento;cartao;giro
;alta;persona1;1000;sim;nao`
		_, err := parseCSV(strings.NewReader(csv))
		if err == nil {
			t.Fatal("expected error for empty cnpj")
		}
	})
}

type failingWriter struct {
	errAfter int
	written  int
}

func (f *failingWriter) Write(p []byte) (int, error) {
	f.written += len(p)
	if f.written > f.errAfter {
		return 0, fmt.Errorf("write fail")
	}
	return len(p), nil
}

func TestClientesToCSV(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		clientes := map[string]Cliente{
			"12345678000100": {Cnpj: "12345678000100", Rentabilidade: "alta", Persona: "p1", Investimento: "1000", Cartao: "sim", Giro: "nao"},
			"98765432100099": {Cnpj: "98765432100099", Rentabilidade: "baixa", Persona: "p2", Investimento: "500", Cartao: "nao", Giro: "sim"},
		}

		data, err := clientesToCSV(clientes)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		if len(lines) != 3 {
			t.Fatalf("expected 3 lines, got %d", len(lines))
		}
		if !strings.HasPrefix(lines[0], "cnpj;") {
			t.Errorf("expected header, got %s", lines[0])
		}
	})

	t.Run("empty", func(t *testing.T) {
		data, err := clientesToCSV(map[string]Cliente{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !bytes.Equal(data, []byte("cnpj;rentabilidade;persona;investimento;cartao;giro\n")) {
			t.Errorf("unexpected output: %s", string(data))
		}
	})

	t.Run("writer error header", func(t *testing.T) {
		saveWriter := csvNewWriter
		csvNewWriter = func(io.Writer) *csv.Writer { return csv.NewWriter(&failingWriter{errAfter: 1}) }
		defer func() { csvNewWriter = saveWriter }()

		_, err := clientesToCSV(map[string]Cliente{"12345678000100": {}})
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("writer error row", func(t *testing.T) {
		saveWriter := csvNewWriter
		csvNewWriter = func(io.Writer) *csv.Writer { return csv.NewWriter(&failingWriter{errAfter: 40}) }
		defer func() { csvNewWriter = saveWriter }()

		_, err := clientesToCSV(map[string]Cliente{
			"12345678000100": {Cnpj: "12345678000100", Rentabilidade: "alta", Persona: "p", Investimento: "100", Cartao: "s", Giro: "n"},
		})
		if err == nil {
			t.Fatal("expected error")
		}
	})
}
