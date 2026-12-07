//go:build integration

package engine

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/EnnioSimoes/synkgo/internal/config"
	"github.com/EnnioSimoes/synkgo/internal/db"
	"github.com/EnnioSimoes/synkgo/internal/dto"
	"github.com/EnnioSimoes/synkgo/internal/masker"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// TestSync_Integration valida o fluxo completo de TRUNCATE + batch INSERT + worker pool
// contra um MySQL real (ex.: docker-compose ou GitHub Actions).
//
// Execute com:
//
//	go test -tags=integration -race -v ./internal/engine
func TestSync_Integration(t *testing.T) {
	ctx := context.Background()

	host := envOrDefault("SYNKGO_TEST_HOST", "127.0.0.1")
	port := envOrDefault("SYNKGO_TEST_PORT", "3306")
	user := envOrDefault("SYNKGO_TEST_USER", "root")
	pass := envOrDefault("SYNKGO_TEST_PASS", "root")

	srcCfg := dto.Database{
		Host:     host,
		Port:     port,
		Username: user,
		Password: pass,
		Database: envOrDefault("SYNKGO_TEST_SRC_DB", "database_source"),
	}
	dstCfg := dto.Database{
		Host:     host,
		Port:     port,
		Username: user,
		Password: pass,
		Database: envOrDefault("SYNKGO_TEST_DST_DB", "database_destination"),
	}

	srcDB, err := db.Open(srcCfg)
	if err != nil {
		t.Fatalf("opening source db: %v", err)
	}
	defer srcDB.Close()

	dstDB, err := db.Open(dstCfg)
	if err != nil {
		t.Fatalf("opening destination db: %v", err)
	}
	defer dstDB.Close()

	// Prepara tabelas temporárias de teste em ambos os bancos
	tables := []string{"it_items", "it_orders"}
	for _, tbl := range tables {
		ddl := "CREATE TABLE IF NOT EXISTS `" + tbl + "` (`id` INT PRIMARY KEY, `name` VARCHAR(64) NOT NULL)"
		if _, err := srcDB.ExecContext(ctx, ddl); err != nil {
			t.Fatalf("creating source table %s: %v", tbl, err)
		}
		if _, err := dstDB.ExecContext(ctx, ddl); err != nil {
			t.Fatalf("creating dest table %s: %v", tbl, err)
		}
		t.Cleanup(func() {
			_, _ = srcDB.Exec("DROP TABLE IF EXISTS `" + tbl + "`")
			_, _ = dstDB.Exec("DROP TABLE IF EXISTS `" + tbl + "`")
		})
	}

	// Popula origem com 5 linhas em cada tabela e coloca lixo no destino para validar o TRUNCATE
	for _, tbl := range tables {
		if _, err := srcDB.ExecContext(ctx, "TRUNCATE TABLE `"+tbl+"`"); err != nil {
			t.Fatalf("truncating source %s: %v", tbl, err)
		}
		for i := 1; i <= 5; i++ {
			if _, err := srcDB.ExecContext(ctx, "INSERT INTO `"+tbl+"` (`id`, `name`) VALUES (?, ?)", i, "row"); err != nil {
				t.Fatalf("seeding source %s: %v", tbl, err)
			}
		}
		if _, err := dstDB.ExecContext(ctx, "TRUNCATE TABLE `"+tbl+"`"); err != nil {
			t.Fatalf("truncating dest %s: %v", tbl, err)
		}
		if _, err := dstDB.ExecContext(ctx, "INSERT INTO `"+tbl+"` (`id`, `name`) VALUES (999, 'stale')"); err != nil {
			t.Fatalf("seeding stale dest %s: %v", tbl, err)
		}
	}

	cfgPath := filepath.Join(t.TempDir(), "synkgo.json")
	if err := config.Save(cfgPath, dto.Config{
		DatabaseSource:      srcCfg,
		DatabaseDestination: dstCfg,
		Tables:              tables,
		Masking: map[string]map[string]string{
			"it_items": {"name": masker.RuleName},
		},
	}); err != nil {
		t.Fatalf("saving temp config: %v", err)
	}

	// 1. Valida dry-run (não deve apagar o registro stale no destino)
	if err := Sync(ctx, SyncOptions{
		ConfigPath: cfgPath,
		Workers:    2,
		BatchSize:  2,
		DryRun:     true,
	}); err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}

	var countAfterDryRun int
	if err := dstDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM `it_items`").Scan(&countAfterDryRun); err != nil {
		t.Fatalf("counting dest after dry-run: %v", err)
	}
	if countAfterDryRun != 1 {
		t.Fatalf("dry-run modified destination: got %d rows, want 1", countAfterDryRun)
	}

	// 2. Valida sync efetivo em paralelo com batch_size=2 (força múltiplos lotes + lote parcial)
	if err := Sync(ctx, SyncOptions{
		ConfigPath: cfgPath,
		Workers:    2,
		BatchSize:  2,
		Retries:    2,
	}); err != nil {
		t.Fatalf("Sync() failed: %v", err)
	}

	for _, tbl := range tables {
		var count int
		if err := dstDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM `"+tbl+"`").Scan(&count); err != nil {
			t.Fatalf("counting dest %s: %v", tbl, err)
		}
		if count != 5 {
			t.Errorf("table %s: got %d rows in destination, want 5", tbl, count)
		}
	}

	var maskedName string
	if err := dstDB.QueryRowContext(ctx, "SELECT `name` FROM `it_items` WHERE `id` = 1").Scan(&maskedName); err != nil {
		t.Fatalf("reading masked row: %v", err)
	}
	if maskedName == "row" || maskedName == "" {
		t.Errorf("expected masked name different from original 'row', got %q", maskedName)
	}
}
