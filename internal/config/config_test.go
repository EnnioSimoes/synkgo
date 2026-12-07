package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/EnnioSimoes/synkgo/internal/dto"
	"github.com/EnnioSimoes/synkgo/internal/masker"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "synkgo.json")

	want := dto.Config{
		DatabaseSource: dto.Database{
			Host:     "localhost",
			Port:     "3306",
			Username: "root",
			Password: "secret",
			Database: "src_db",
		},
		DatabaseDestination: dto.Database{
			Host:     "localhost",
			Port:     "3307",
			Username: "root",
			Password: "secret",
			Database: "dst_db",
		},
		Tables: []string{"clientes", "pedidos"},
	}

	if err := Save(path, want); err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("os.Stat() failed: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("config file perm = %o, want 0600", perm)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if got.DatabaseSource != want.DatabaseSource {
		t.Errorf("DatabaseSource = %+v, want %+v", got.DatabaseSource, want.DatabaseSource)
	}
	if got.DatabaseDestination != want.DatabaseDestination {
		t.Errorf("DatabaseDestination = %+v, want %+v", got.DatabaseDestination, want.DatabaseDestination)
	}
	if !slices.Equal(got.Tables, want.Tables) {
		t.Errorf("Tables = %v, want %v", got.Tables, want.Tables)
	}
}

func TestLoad_NotFound(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil {
		t.Fatal("Load() expected error for missing file, got nil")
	}
}

func TestLoad_EnvPasswordOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "synkgo.json")
	if err := Save(path, dto.Config{
		DatabaseSource:      dto.Database{Password: "file_src"},
		DatabaseDestination: dto.Database{Password: "file_dst"},
	}); err != nil {
		t.Fatalf("Save() failed: %v", err)
	}

	t.Setenv(EnvSourcePassword, "env_src")
	t.Setenv(EnvDestPassword, "env_dst")

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	if got.DatabaseSource.Password != "env_src" {
		t.Errorf("source password = %q, want %q", got.DatabaseSource.Password, "env_src")
	}
	if got.DatabaseDestination.Password != "env_dst" {
		t.Errorf("dest password = %q, want %q", got.DatabaseDestination.Password, "env_dst")
	}
}

func TestWriteTemplate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "synkgo.json")

	if err := WriteTemplate(path, false); err != nil {
		t.Fatalf("WriteTemplate(first) failed: %v", err)
	}

	// Não deve sobrescrever sem force=true
	if err := WriteTemplate(path, false); err == nil {
		t.Fatal("WriteTemplate(existing, force=false) expected error, got nil")
	}

	// Deve sobrescrever com force=true
	if err := WriteTemplate(path, true); err != nil {
		t.Fatalf("WriteTemplate(existing, force=true) failed: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load(template) failed: %v", err)
	}
	if len(cfg.Masking) == 0 {
		t.Fatal("expected template to include masking examples")
	}
	if err := masker.ValidateRules(cfg.Masking); err != nil {
		t.Fatalf("template masking rules are invalid: %v", err)
	}
}

func TestResolvePath(t *testing.T) {
	tests := []struct {
		name           string
		explicitConfig string
		env            string
		want           string
		wantErr        bool
	}{
		{"default", "", "", "synkgo.json", false},
		{"env hml", "", "hml", "synkgo-hml.json", false},
		{"env dev_local", "", "dev_local", "synkgo-dev_local.json", false},
		{"explicit config", "custom/my.json", "", "custom/my.json", false},
		{"both flags conflict", "a.json", "hml", "", true},
		{"invalid env traversal", "", "../etc", "", true},
		{"invalid env space", "", "my env", "", true},
	}

	for _, tc := range tests {
		got, err := ResolvePath(tc.explicitConfig, tc.env)
		if tc.wantErr {
			if err == nil {
				t.Errorf("%s: expected error, got nil (path=%q)", tc.name, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error: %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: ResolvePath(%q, %q) = %q, want %q", tc.name, tc.explicitConfig, tc.env, got, tc.want)
		}
	}
}

func TestDiscoverFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"synkgo.json", "synkgo-dev.json", "synkgo-hml.json", "other.json", "synkgo-backup.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600); err != nil {
			t.Fatalf("creating %s: %v", name, err)
		}
	}

	got, err := DiscoverFiles(dir)
	if err != nil {
		t.Fatalf("DiscoverFiles() error: %v", err)
	}

	want := []string{
		filepath.Join(dir, "synkgo-dev.json"),
		filepath.Join(dir, "synkgo-hml.json"),
		filepath.Join(dir, "synkgo.json"),
	}
	if !slices.Equal(got, want) {
		t.Errorf("DiscoverFiles() = %v, want %v", got, want)
	}
}
