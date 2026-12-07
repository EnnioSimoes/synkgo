package db

import (
	"context"
	"database/sql"
	"fmt"
	"net"

	"github.com/EnnioSimoes/synkgo/internal/dto"
	"github.com/go-sql-driver/mysql"
)

// BuildDSN constrói a string de conexão MySQL usando mysql.Config,
// garantindo o escape seguro de senhas com caracteres especiais.
func BuildDSN(cfg dto.Database) string {
	mc := mysql.NewConfig()
	mc.User = cfg.Username
	mc.Passwd = cfg.Password
	mc.Net = "tcp"
	if cfg.Host != "" || cfg.Port != "" {
		mc.Addr = net.JoinHostPort(cfg.Host, cfg.Port)
	}
	mc.DBName = cfg.Database
	return mc.FormatDSN()
}

// Open abre um pool de conexões com o banco MySQL descrito em cfg.
func Open(cfg dto.Database) (*sql.DB, error) {
	conn, err := sql.Open("mysql", BuildDSN(cfg))
	if err != nil {
		return nil, fmt.Errorf("opening mysql connection: %w", err)
	}
	return conn, nil
}

// ListTables retorna todas as tabelas disponíveis no banco conectado.
func ListTables(ctx context.Context, conn *sql.DB) ([]string, error) {
	rows, err := conn.QueryContext(ctx, "SHOW TABLES")
	if err != nil {
		return nil, fmt.Errorf("listing tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			return nil, fmt.Errorf("scanning table name: %w", err)
		}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating tables: %w", err)
	}
	return tables, nil
}

// MatchTables retorna as tabelas presentes tanto na origem quanto no destino,
// preservando a ordem da lista de origem.
func MatchTables(source, destination []string) []string {
	destSet := make(map[string]struct{}, len(destination))
	for _, t := range destination {
		destSet[t] = struct{}{}
	}

	var matched []string
	for _, t := range source {
		if _, ok := destSet[t]; ok {
			matched = append(matched, t)
		}
	}
	return matched
}
