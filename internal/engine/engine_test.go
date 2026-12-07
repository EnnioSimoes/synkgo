package engine

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestIsValidTableName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"clientes", true},
		{"vendas_2025", true},
		{"Table1", true},
		{"", false},
		{"clientes; DROP TABLE vendas", false},
		{"clientes`", false},
		{"db.clientes", false},
		{"clientes--", false},
	}

	for _, tc := range tests {
		got := isValidTableName(tc.name)
		if got != tc.want {
			t.Errorf("isValidTableName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestBuildBatchInsertQuery(t *testing.T) {
	gotSingle := buildBatchInsertQuery("pedidos", []string{"id", "order", "total"}, 1)
	wantSingle := "INSERT INTO `pedidos` (`id`,`order`,`total`) VALUES (?,?,?)"
	if gotSingle != wantSingle {
		t.Errorf("single row = %q, want %q", gotSingle, wantSingle)
	}

	gotMulti := buildBatchInsertQuery("pedidos", []string{"id", "total"}, 3)
	wantMulti := "INSERT INTO `pedidos` (`id`,`total`) VALUES (?,?),(?,?),(?,?)"
	if gotMulti != wantMulti {
		t.Errorf("multi row = %q, want %q", gotMulti, wantMulti)
	}
}

func TestEffectiveBatchSize(t *testing.T) {
	tests := []struct {
		name       string
		requested  int
		numColumns int
		want       int
	}{
		{"normal", 500, 10, 500},
		{"default when zero", 0, 10, DefaultBatchSize},
		{"capped by mysql placeholder limit", 1000, 200, maxMySQLPlaceholders / 200},
		{"zero columns safe fallback", 500, 0, 1},
	}

	for _, tc := range tests {
		got := effectiveBatchSize(tc.requested, tc.numColumns)
		if got != tc.want {
			t.Errorf("%s: effectiveBatchSize(%d, %d) = %d, want %d",
				tc.name, tc.requested, tc.numColumns, got, tc.want)
		}
	}
}

func TestRunWorkerPool_RespectsWorkerLimit(t *testing.T) {
	tables := []string{"t1", "t2", "t3", "t4", "t5", "t6"}
	maxWorkers := 2

	var active atomic.Int32
	var peak atomic.Int32

	results := runWorkerPool(context.Background(), tables, maxWorkers, func(ctx context.Context, workerID int, table string) (int, error) {
		cur := active.Add(1)
		for {
			prev := peak.Load()
			if cur <= prev || peak.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(15 * time.Millisecond)
		active.Add(-1)
		return 10, nil
	})

	if len(results) != len(tables) {
		t.Fatalf("got %d results, want %d", len(results), len(tables))
	}
	if peak.Load() > int32(maxWorkers) {
		t.Errorf("peak concurrent workers = %d, exceeded limit %d", peak.Load(), maxWorkers)
	}
	if peak.Load() < 2 {
		t.Errorf("expected concurrent execution (peak >= 2), got %d", peak.Load())
	}
}

func TestRunWorkerPool_IsolatesErrorsPerTable(t *testing.T) {
	tables := []string{"ok1", "fail", "ok2"}
	sentinel := errors.New("boom")

	results := runWorkerPool(context.Background(), tables, 3, func(ctx context.Context, workerID int, table string) (int, error) {
		if table == "fail" {
			return 0, sentinel
		}
		return 5, nil
	})

	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}

	okCount := 0
	failCount := 0
	for _, r := range results {
		if r.Err != nil {
			if !errors.Is(r.Err, sentinel) {
				t.Errorf("unexpected error for %s: %v", r.Table, r.Err)
			}
			failCount++
		} else {
			okCount++
		}
	}

	if okCount != 2 || failCount != 1 {
		t.Errorf("got ok=%d fail=%d, want ok=2 fail=1", okCount, failCount)
	}
}

func TestRetryWithBackoff_SucceedsAfterTransientFailures(t *testing.T) {
	attempts := 0
	got, err := retryWithBackoff(context.Background(), 3, time.Millisecond, func(attempt int) (int, error) {
		attempts++
		if attempts < 3 {
			return 0, errors.New("temporary network glitch")
		}
		return 42, nil
	})
	if err != nil {
		t.Fatalf("retryWithBackoff() unexpected error: %v", err)
	}
	if got != 42 || attempts != 3 {
		t.Errorf("got (%d, attempts=%d), want (42, attempts=3)", got, attempts)
	}
}

func TestRetryWithBackoff_RespectsContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	attempts := 0
	_, err := retryWithBackoff(ctx, 5, 50*time.Millisecond, func(attempt int) (int, error) {
		attempts++
		cancel()
		return 0, errors.New("transient error")
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
	if attempts != 1 {
		t.Errorf("expected 1 attempt before cancel, got %d", attempts)
	}
}
