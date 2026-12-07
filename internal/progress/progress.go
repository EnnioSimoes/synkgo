package progress

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// Bar exibe o progresso concorrente da sincronização de tabelas no terminal.
// Todos os métodos são seguros para uso simultâneo por múltiplas goroutines.
type Bar struct {
	mu        sync.Mutex
	out       io.Writer
	total     int
	completed int
	failed    int
	rows      int
	width     int
	start     time.Time
}

// New cria uma nova barra de progresso para total tabelas escrevendo em out.
func New(total int, out io.Writer) *Bar {
	if total < 0 {
		total = 0
	}
	return &Bar{
		out:   out,
		total: total,
		width: 24,
		start: time.Now(),
	}
}

// Record registra a conclusão de uma tabela (sucesso ou erro) e redesenha a barra.
func (b *Bar) Record(workerID int, table string, rows int, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.completed++
	if err != nil {
		b.failed++
		fmt.Fprintf(b.out, "\r\033[K[worker %d] ❌ %s: %v\n", workerID, table, err)
	} else {
		b.rows += rows
		fmt.Fprintf(b.out, "\r\033[K[worker %d] ✅ %s (%d row(s))\n", workerID, table, rows)
	}

	b.renderLocked()
}

// Finish finaliza a renderização da barra movendo o cursor para a próxima linha.
func (b *Bar) Finish() {
	b.mu.Lock()
	defer b.mu.Unlock()
	fmt.Fprintln(b.out)
}

func (b *Bar) renderLocked() {
	pct := 100
	filled := b.width
	if b.total > 0 {
		pct = (b.completed * 100) / b.total
		filled = (b.completed * b.width) / b.total
	}
	if filled > b.width {
		filled = b.width
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", b.width-filled)
	elapsed := time.Since(b.start).Round(100 * time.Millisecond)

	status := fmt.Sprintf("\r[%s] %3d%% (%d/%d tables | %d rows | %s)",
		bar, pct, b.completed, b.total, b.rows, elapsed)
	if b.failed > 0 {
		status += fmt.Sprintf(" | %d failed", b.failed)
	}
	fmt.Fprint(b.out, status)
}
