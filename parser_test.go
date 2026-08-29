package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestParseKey(t *testing.T) {
	date := today()

	t.Run("valid INCLUIR", func(t *testing.T) {
		key := fmt.Sprintf("INCLUIR-%s.csv", date)
		got := parseKey(key)
		if !got.Ok || got.Op != opIncluir || got.Date != date {
			t.Fatalf("parseKey(%s) = %+v", key, got)
		}
	})

	t.Run("valid ALTERAR", func(t *testing.T) {
		key := fmt.Sprintf("ALTERAR-%s.csv", date)
		got := parseKey(key)
		if !got.Ok || got.Op != opAlterar || got.Date != date {
			t.Fatalf("parseKey(%s) = %+v", key, got)
		}
	})

	t.Run("valid REMOVER", func(t *testing.T) {
		key := fmt.Sprintf("REMOVER-%s.csv", date)
		got := parseKey(key)
		if !got.Ok || got.Op != opRemover || got.Date != date {
			t.Fatalf("parseKey(%s) = %+v", key, got)
		}
	})

	t.Run("invalid suffix", func(t *testing.T) {
		got := parseKey("INCLUIR-2026-08-27.txt")
		if got.Ok {
			t.Fatal("expected invalid suffix")
		}
	})

	t.Run("wrong number of parts", func(t *testing.T) {
		got := parseKey("INCLUIR-2026-08-27-extra.csv")
		if got.Ok {
			t.Fatal("expected wrong number of parts")
		}
	})

	t.Run("invalid prefix", func(t *testing.T) {
		got := parseKey("INVALID-2026-08-27.csv")
		if got.Ok {
			t.Fatal("expected invalid prefix")
		}
	})

	t.Run("invalid date", func(t *testing.T) {
		got := parseKey("INCLUIR-2026-99-99.csv")
		if got.Ok {
			t.Fatal("expected invalid date")
		}
	})

	t.Run("path with folder", func(t *testing.T) {
		key := fmt.Sprintf("uploads/INCLUIR-%s.csv", date)
		got := parseKey(key)
		if !got.Ok || got.Op != opIncluir || got.Date != date {
			t.Fatalf("parseKey(%s) = %+v", key, got)
		}
	})
}

func TestIsValidPrefix(t *testing.T) {
	for _, op := range []operation{opIncluir, opAlterar, opRemover} {
		if !isValidPrefix(op) {
			t.Errorf("expected %s to be valid", op)
		}
	}
	if isValidPrefix("INVALID") {
		t.Error("expected INVALID to be invalid")
	}
}

func TestToday(t *testing.T) {
	got := today()
	want := time.Now().UTC().Format(dateLayout)
	if got != want {
		t.Fatalf("today() = %s, want %s", got, want)
	}

	if !strings.Contains(got, "-") {
		t.Fatal("expected date with hyphens")
	}
}
