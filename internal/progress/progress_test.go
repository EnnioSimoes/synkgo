package progress

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestBar_ConcurrentRecord(t *testing.T) {
	var buf bytes.Buffer
	bar := New(4, &buf)

	var wg sync.WaitGroup
	tables := []string{"clientes", "pedidos", "produtos", "vendas"}
	for i, tbl := range tables {
		wg.Add(1)
		go func(id int, name string) {
			defer wg.Done()
			if name == "produtos" {
				bar.Record(id, name, 0, errors.New("timeout"))
				return
			}
			bar.Record(id, name, 100, nil)
		}(i+1, tbl)
	}
	wg.Wait()
	bar.Finish()

	out := buf.String()
	if !strings.Contains(out, "100% (4/4 tables | 300 rows") {
		t.Errorf("expected final progress summary in output, got:\n%s", out)
	}
	if !strings.Contains(out, "1 failed") {
		t.Errorf("expected failure counter in output, got:\n%s", out)
	}
}
