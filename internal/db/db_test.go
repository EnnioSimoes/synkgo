package db

import (
	"slices"
	"testing"

	"github.com/EnnioSimoes/synkgo/internal/dto"
)

func TestBuildDSN(t *testing.T) {
	cfg := dto.Database{
		Host:     "localhost",
		Port:     "3306",
		Username: "root",
		Password: "secret",
		Database: "mydb",
	}
	got := BuildDSN(cfg)
	want := "root:secret@tcp(localhost:3306)/mydb"
	if got != want {
		t.Errorf("BuildDSN() = %q, want %q", got, want)
	}
}

func TestBuildDSN_SpecialCharsInPassword(t *testing.T) {
	cfg := dto.Database{
		Host:     "127.0.0.1",
		Port:     "3306",
		Username: "admin",
		Password: "p@ss/w:rd?1",
		Database: "appdb",
	}
	got := BuildDSN(cfg)
	if got == "" {
		t.Fatal("BuildDSN() returned empty string")
	}
	// Verifica que o DSN gerado é válido ao fazer parse de volta.
	if _, err := Open(cfg); err != nil {
		t.Fatalf("Open() failed for DSN with special chars: %v", err)
	}
}

func TestMatchTables(t *testing.T) {
	source := []string{"clientes", "pedidos", "only_src", "vendas"}
	dest := []string{"vendas", "only_dst", "clientes"}

	got := MatchTables(source, dest)
	want := []string{"clientes", "vendas"}
	if !slices.Equal(got, want) {
		t.Errorf("MatchTables() = %v, want %v", got, want)
	}
}

func TestMatchTables_Empty(t *testing.T) {
	got := MatchTables([]string{"a"}, []string{"b"})
	if len(got) != 0 {
		t.Errorf("MatchTables() = %v, want empty", got)
	}
}
