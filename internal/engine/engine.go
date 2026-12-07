package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/EnnioSimoes/synkgo/internal/config"
	"github.com/EnnioSimoes/synkgo/internal/db"
	"github.com/EnnioSimoes/synkgo/internal/masker"
	"github.com/EnnioSimoes/synkgo/internal/progress"
	_ "github.com/go-sql-driver/mysql"
)

const (
	// DefaultBatchSize é o número padrão de linhas por comando INSERT em lote.
	DefaultBatchSize = 500
	// DefaultRetries é o número padrão de retentativas em caso de falha temporária.
	DefaultRetries = 3
	// defaultRetryBaseDelay é o intervalo inicial do backoff exponencial.
	defaultRetryBaseDelay = 500 * time.Millisecond
	// maxMySQLPlaceholders fica abaixo do limite de 65.535 placeholders do protocolo MySQL.
	maxMySQLPlaceholders = 65000
)

var validTableNameRe = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// SyncOptions configura a execução da sincronização.
type SyncOptions struct {
	// ConfigPath define o arquivo de configuração (padrão: synkgo.json).
	ConfigPath string
	// Tables sobrescreve a lista de tabelas do synkgo.json quando preenchida.
	Tables []string
	// Workers define quantas goroutines rodam em paralelo (mínimo 1).
	Workers int
	// BatchSize define quantas linhas são inseridas por query INSERT (padrão: 500).
	BatchSize int
	// Retries define quantas retentativas fazer em falhas temporárias por tabela.
	Retries int
	// DryRun apenas conta as linhas na origem e no destino sem alterar dados.
	DryRun bool
}

// TableResult representa o resultado da cópia de uma tabela.
type TableResult struct {
	Table string
	Rows  int
	Err   error
}

// retryWithBackoff executa fn até (maxRetries + 1) vezes com espera exponencial,
// respeitando o cancelamento do context (ex.: Ctrl+C).
func retryWithBackoff[T any](
	ctx context.Context,
	maxRetries int,
	baseDelay time.Duration,
	fn func(attempt int) (T, error),
) (T, error) {
	if maxRetries < 0 {
		maxRetries = 0
	}

	var zero T
	var lastErr error
	delay := baseDelay

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if ctx.Err() != nil {
			return zero, ctx.Err()
		}

		res, err := fn(attempt)
		if err == nil {
			return res, nil
		}
		lastErr = err

		if attempt == maxRetries || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			break
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return zero, ctx.Err()
		case <-timer.C:
		}
		delay *= 2
	}

	return zero, lastErr
}

// isValidTableName verifica nomes de tabela válidos (proteção contra SQL injection).
func isValidTableName(name string) bool {
	return validTableNameRe.MatchString(name)
}

// effectiveBatchSize ajusta o tamanho do lote para não ultrapassar o limite
// de placeholders (?) do MySQL em tabelas com muitas colunas.
func effectiveBatchSize(requested, numColumns int) int {
	if requested <= 0 {
		requested = DefaultBatchSize
	}
	if numColumns <= 0 {
		return 1
	}
	maxRows := maxMySQLPlaceholders / numColumns
	if maxRows < 1 {
		return 1
	}
	if requested > maxRows {
		return maxRows
	}
	return requested
}

// buildBatchInsertQuery monta um INSERT multi-row com crases na tabela e nas colunas.
func buildBatchInsertQuery(tableName string, columns []string, rowCount int) string {
	quotedCols := make([]string, len(columns))
	for i, col := range columns {
		quotedCols[i] = fmt.Sprintf("`%s`", col)
	}
	rowPlaceholder := "(" + strings.TrimRight(strings.Repeat("?,", len(columns)), ",") + ")"
	valueGroups := strings.TrimRight(strings.Repeat(rowPlaceholder+",", rowCount), ",")

	return fmt.Sprintf("INSERT INTO `%s` (%s) VALUES %s",
		tableName, strings.Join(quotedCols, ","), valueGroups)
}

// runWorkerPool executa fn para cada tabela de forma concorrente, respeitando
// o limite máximo de workers simultâneos.
func runWorkerPool(
	ctx context.Context,
	tables []string,
	workers int,
	fn func(ctx context.Context, workerID int, tableName string) (int, error),
) []TableResult {
	if len(tables) == 0 {
		return nil
	}
	if workers <= 0 {
		workers = 1
	}
	if workers > len(tables) {
		workers = len(tables)
	}

	jobs := make(chan string, len(tables))
	resultsCh := make(chan TableResult, len(tables))

	var wg sync.WaitGroup
	for w := 1; w <= workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for tableName := range jobs {
				if ctx.Err() != nil {
					resultsCh <- TableResult{Table: tableName, Err: ctx.Err()}
					continue
				}
				rows, err := fn(ctx, workerID, tableName)
				resultsCh <- TableResult{
					Table: tableName,
					Rows:  rows,
					Err:   err,
				}
			}
		}(w)
	}

	for _, tableName := range tables {
		jobs <- tableName
	}
	close(jobs)

	wg.Wait()
	close(resultsCh)

	results := make([]TableResult, 0, len(tables))
	for res := range resultsCh {
		results = append(results, res)
	}
	return results
}

func flushBatch(ctx context.Context, conn *sql.Conn, tableName string, columns []string, rowCount int, args []any) error {
	query := buildBatchInsertQuery(tableName, columns, rowCount)
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("inserting batch of %d row(s) into %s: %w", rowCount, tableName, err)
	}
	return nil
}

func dryRunTable(ctx context.Context, dbSource, dbDestination *sql.DB, tableName string) (int, int, error) {
	if !isValidTableName(tableName) {
		return 0, 0, fmt.Errorf("invalid table name: %q", tableName)
	}

	var srcCount, dstCount int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM `%s`", tableName)

	if err := dbSource.QueryRowContext(ctx, countQuery).Scan(&srcCount); err != nil {
		return 0, 0, fmt.Errorf("counting source rows in %s: %w", tableName, err)
	}
	if err := dbDestination.QueryRowContext(ctx, countQuery).Scan(&dstCount); err != nil {
		return 0, 0, fmt.Errorf("counting destination rows in %s: %w", tableName, err)
	}
	return srcCount, dstCount, nil
}

// buildColumnMaskIndex mapeia índice da coluna -> regra de máscara para acesso O(1) por linha.
func buildColumnMaskIndex(columns []string, tableMask map[string]string) map[int]string {
	if len(tableMask) == 0 {
		return nil
	}
	idx := make(map[int]string, len(tableMask))
	for i, col := range columns {
		if rule, ok := tableMask[col]; ok {
			idx[i] = rule
		}
	}
	return idx
}

// syncTable copia os dados de uma única tabela em lotes usando uma conexão
// dedicada no banco de destino para isolar SET FOREIGN_KEY_CHECKS na sessão.
func syncTable(ctx context.Context, dbSource, dbDestination *sql.DB, tableName string, batchSize int, tableMask map[string]string) (int, error) {
	if !isValidTableName(tableName) {
		return 0, fmt.Errorf("invalid table name: %q", tableName)
	}

	rows, err := dbSource.QueryContext(ctx, fmt.Sprintf("SELECT * FROM `%s`", tableName))
	if err != nil {
		return 0, fmt.Errorf("selecting data from %s: %w", tableName, err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return 0, fmt.Errorf("getting columns from %s: %w", tableName, err)
	}

	// Pega uma conexão exclusiva do pool para esta tabela/goroutine.
	destConn, err := dbDestination.Conn(ctx)
	if err != nil {
		return 0, fmt.Errorf("acquiring destination connection for %s: %w", tableName, err)
	}
	defer destConn.Close()

	// Desabilita foreign keys nesta sessão e garante a reativação ao sair.
	if _, err := destConn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 0"); err != nil {
		return 0, fmt.Errorf("disabling foreign key checks for %s: %w", tableName, err)
	}
	defer func() {
		_, _ = destConn.ExecContext(context.Background(), "SET FOREIGN_KEY_CHECKS = 1")
	}()

	if _, err := destConn.ExecContext(ctx, fmt.Sprintf("TRUNCATE TABLE `%s`", tableName)); err != nil {
		return 0, fmt.Errorf("truncating table %s: %w", tableName, err)
	}

	effBatch := effectiveBatchSize(batchSize, len(columns))
	maskByIdx := buildColumnMaskIndex(columns, tableMask)
	args := make([]any, 0, effBatch*len(columns))
	batchRows := 0
	totalRows := 0

	for rows.Next() {
		if ctx.Err() != nil {
			return totalRows, ctx.Err()
		}

		values := make([]any, len(columns))
		valuePtrs := make([]any, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return totalRows, fmt.Errorf("scanning row in %s: %w", tableName, err)
		}

		for colIdx, rule := range maskByIdx {
			masked, err := masker.Apply(rule, values[colIdx])
			if err != nil {
				return totalRows, fmt.Errorf("masking %s.%s: %w", tableName, columns[colIdx], err)
			}
			values[colIdx] = masked
		}

		args = append(args, values...)
		batchRows++

		if batchRows == effBatch {
			if err := flushBatch(ctx, destConn, tableName, columns, batchRows, args); err != nil {
				return totalRows, err
			}
			totalRows += batchRows
			args = args[:0] // Reaproveita o slice subjacente para reduzir alocações
			batchRows = 0
		}
	}

	if err := rows.Err(); err != nil {
		return totalRows, fmt.Errorf("iterating rows for %s: %w", tableName, err)
	}

	// Envia o último lote parcial, se houver linhas pendentes.
	if batchRows > 0 {
		if err := flushBatch(ctx, destConn, tableName, columns, batchRows, args); err != nil {
			return totalRows, err
		}
		totalRows += batchRows
	}

	return totalRows, nil
}

// Sync copia os dados das tabelas configuradas do banco de origem para o
// banco de destino de forma assíncrona em lotes, respeitando opts.Workers.
func Sync(ctx context.Context, opts SyncOptions) error {
	// 1. Carregar configuração e validar regras de mascaramento
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	if err := masker.ValidateRules(cfg.Masking); err != nil {
		return err
	}

	tablesToSync := cfg.Tables
	if len(opts.Tables) > 0 {
		tablesToSync = opts.Tables
	}
	if len(tablesToSync) == 0 {
		return errors.New("no tables specified for sync (configure synkgo.json or pass --tables)")
	}

	workers := opts.Workers
	if workers <= 0 {
		workers = 1
	}

	batchSize := opts.BatchSize
	if batchSize <= 0 {
		batchSize = DefaultBatchSize
	}

	retries := opts.Retries
	if retries < 0 {
		retries = 0
	}

	// 2. Conectar aos bancos usando as credenciais configuradas
	dbSource, err := db.Open(cfg.DatabaseSource)
	if err != nil {
		return fmt.Errorf("opening source db: %w", err)
	}
	defer dbSource.Close()
	dbSource.SetMaxOpenConns(workers)

	dbDestination, err := db.Open(cfg.DatabaseDestination)
	if err != nil {
		return fmt.Errorf("opening destination db: %w", err)
	}
	defer dbDestination.Close()
	dbDestination.SetMaxOpenConns(workers)

	// 3. Testar conexões
	if err := dbSource.PingContext(ctx); err != nil {
		return fmt.Errorf("source db unreachable: %w", err)
	}
	if err := dbDestination.PingContext(ctx); err != nil {
		return fmt.Errorf("destination db unreachable: %w", err)
	}

	activeWorkers := min(workers, len(tablesToSync))
	if opts.DryRun {
		fmt.Printf("DRY-RUN: checking %d table(s) using %d worker(s) (no data will be modified)\n",
			len(tablesToSync), activeWorkers)
	} else {
		fmt.Printf("Starting async synchronization for %d table(s) using %d worker(s) (batch size: %d): %v\n",
			len(tablesToSync), activeWorkers, batchSize, tablesToSync)
	}

	// 4. Processar tabelas em paralelo via worker pool
	var bar *progress.Bar
	if !opts.DryRun {
		bar = progress.New(len(tablesToSync), os.Stdout)
	}

	results := runWorkerPool(ctx, tablesToSync, workers, func(ctx context.Context, workerID int, tableName string) (int, error) {
		tableMask := cfg.Masking[tableName]
		if opts.DryRun {
			srcCount, dstCount, err := dryRunTable(ctx, dbSource, dbDestination, tableName)
			if err != nil {
				fmt.Printf("[worker %d] ❌ Dry-run failed for %s: %v\n", workerID, tableName, err)
				return 0, err
			}
			maskNote := ""
			if len(tableMask) > 0 {
				cols := make([]string, 0, len(tableMask))
				for col, rule := range tableMask {
					cols = append(cols, fmt.Sprintf("%s:%s", col, rule))
				}
				maskNote = fmt.Sprintf(" [masking: %s]", strings.Join(cols, ", "))
			}
			fmt.Printf("[worker %d] 🔍 %s: %d row(s) in source -> would replace %d row(s) in destination%s\n",
				workerID, tableName, srcCount, dstCount, maskNote)
			return srcCount, nil
		}

		rows, err := retryWithBackoff(ctx, retries, defaultRetryBaseDelay, func(attempt int) (int, error) {
			return syncTable(ctx, dbSource, dbDestination, tableName, batchSize, tableMask)
		})
		bar.Record(workerID, tableName, rows, err)
		return rows, err
	})

	if bar != nil {
		bar.Finish()
	}

	var syncErrs []error
	for _, res := range results {
		if res.Err != nil {
			syncErrs = append(syncErrs, fmt.Errorf("table %s: %w", res.Table, res.Err))
		}
	}
	if len(syncErrs) > 0 {
		return errors.Join(syncErrs...)
	}

	if opts.DryRun {
		fmt.Println("\n✅ Dry-run completed (no changes were made).")
	} else {
		fmt.Println("\n🎉 Sync completed successfully!")
	}
	return nil
}
