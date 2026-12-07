package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/EnnioSimoes/synkgo/internal/config/prompts"
	"github.com/EnnioSimoes/synkgo/internal/db"
	"github.com/EnnioSimoes/synkgo/internal/dto"
)

// DefaultFileName é o nome padrão do arquivo de configuração.
const DefaultFileName = "synkgo.json"

var validEnvRe = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// FileNameForEnv retorna o nome padronizado synkgo-<env>.json (ou synkgo.json se env for vazio).
func FileNameForEnv(env string) (string, error) {
	env = strings.TrimSpace(env)
	if env == "" {
		return DefaultFileName, nil
	}
	if !validEnvRe.MatchString(env) {
		return "", fmt.Errorf("invalid environment name %q (use letters, numbers, '-' or '_')", env)
	}
	return fmt.Sprintf("synkgo-%s.json", env), nil
}

// ResolvePath resolve qual arquivo de configuração usar com base em --config e --env.
// Precedência:
//  1. --config explícito (quando informado)
//  2. --env <nome> -> synkgo-<nome>.json
//  3. synkgo.json (padrão)
func ResolvePath(explicitConfig, env string) (string, error) {
	explicitConfig = strings.TrimSpace(explicitConfig)
	env = strings.TrimSpace(env)

	if explicitConfig != "" && env != "" {
		return "", errors.New("cannot use --config and --env together; choose one")
	}
	if explicitConfig != "" {
		return explicitConfig, nil
	}
	return FileNameForEnv(env)
}

// DiscoverFiles lista todos os arquivos synkgo.json e synkgo-*.json em dir.
func DiscoverFiles(dir string) ([]string, error) {
	if dir == "" {
		dir = "."
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory %q: %w", dir, err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == DefaultFileName || (strings.HasPrefix(name, "synkgo-") && strings.HasSuffix(name, ".json")) {
			files = append(files, filepath.Join(dir, name))
		}
	}
	sort.Strings(files)
	return files, nil
}

const (
	// EnvSourcePassword sobrescreve a senha do banco de origem quando definida.
	EnvSourcePassword = "SYNKGO_SOURCE_PASSWORD"
	// EnvDestPassword sobrescreve a senha do banco de destino quando definida.
	EnvDestPassword = "SYNKGO_DEST_PASSWORD"
)

// DefaultTemplate retorna uma configuração completa de exemplo pronta para edição,
// incluindo todos os campos suportados de conexão, tabelas e regras de masking (LGPD).
func DefaultTemplate() dto.Config {
	return dto.Config{
		DatabaseSource: dto.Database{
			Host:     "127.0.0.1",
			Port:     "3306",
			Username: "readonly_user",
			Password: "",
			Database: "database_source",
		},
		DatabaseDestination: dto.Database{
			Host:     "127.0.0.1",
			Port:     "3306",
			Username: "dev_user",
			Password: "",
			Database: "database_destination",
		},
		Tables: []string{
			"clientes",
			"fornecedores",
			"pedidos",
		},
		Masking: map[string]map[string]string{
			"clientes": {
				"nome":  "name",
				"email": "email",
				"cpf":   "cpf",
			},
			"fornecedores": {
				"razao_social": "company",
				"cnpj":         "cnpj",
			},
		},
	}
}

// WriteTemplate grava um arquivo de configuração completo de exemplo em path.
// Se o arquivo já existir e force for false, retorna erro para evitar sobrescrita acidental.
func WriteTemplate(path string, force bool) error {
	if path == "" {
		path = DefaultFileName
	}
	if !force {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("config file %q already exists (use --force to overwrite or --config <other.json>)", path)
		}
	}
	return Save(path, DefaultTemplate())
}

// Save grava a configuração em JSON com permissão 0600 (somente dono lê/escreve).
func Save(path string, cfg dto.Config) error {
	if path == "" {
		path = DefaultFileName
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding config JSON: %w", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("writing config file %q: %w", path, err)
	}
	return nil
}

// Load carrega e decodifica o arquivo de configuração JSON.
func Load(path string) (dto.Config, error) {
	if path == "" {
		path = DefaultFileName
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return dto.Config{}, fmt.Errorf("reading config file %q: %w", path, err)
	}

	var cfg dto.Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return dto.Config{}, fmt.Errorf("decoding config file %q: %w", path, err)
	}

	// Permite sobrescrever senhas por variáveis de ambiente (evita gravar segredos em disco).
	if v, ok := os.LookupEnv(EnvSourcePassword); ok {
		cfg.DatabaseSource.Password = v
	}
	if v, ok := os.LookupEnv(EnvDestPassword); ok {
		cfg.DatabaseDestination.Password = v
	}

	return cfg, nil
}

func promptDatabase(title string) (dto.Database, error) {
	fmt.Printf("\n%s\n", title)

	var d dto.Database
	var err error

	if d.Host, err = prompts.RunPrompt("Host"); err != nil {
		return dto.Database{}, err
	}
	if d.Port, err = prompts.RunPrompt("Port"); err != nil {
		return dto.Database{}, err
	}
	if d.Username, err = prompts.RunPrompt("Username"); err != nil {
		return dto.Database{}, err
	}
	if d.Password, err = prompts.RunPasswordPrompt("Password"); err != nil {
		return dto.Database{}, err
	}
	if d.Database, err = prompts.RunPrompt("Database"); err != nil {
		return dto.Database{}, err
	}
	return d, nil
}

// Initialize cria (se não existir) e atualiza a seleção de tabelas no arquivo de configuração.
func Initialize(ctx context.Context, path string) error {
	if path == "" {
		path = DefaultFileName
	}

	var cfg dto.Config
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		src, err := promptDatabase("Enter database source configuration:")
		if err != nil {
			return err
		}
		dst, err := promptDatabase("Enter database destination configuration:")
		if err != nil {
			return err
		}

		cfg.DatabaseSource = src
		cfg.DatabaseDestination = dst

		if err := Save(path, cfg); err != nil {
			return err
		}
	} else if err != nil {
		return fmt.Errorf("checking config file %q: %w", path, err)
	} else {
		var err error
		cfg, err = Load(path)
		if err != nil {
			return err
		}
	}

	sourceTables, destTables, err := FetchTables(ctx, cfg)
	if err != nil {
		return err
	}

	matchedTables := db.MatchTables(sourceTables, destTables)
	if len(matchedTables) == 0 {
		return errors.New("no matching tables found between source and destination databases")
	}

	fmt.Println("\nSelect tables to sync:")
	selected, err := prompts.RunMultiSelectTablesPrompt(matchedTables, cfg.Tables)
	if err != nil {
		return err
	}

	cfg.Tables = selected
	return Save(path, cfg)
}

// FetchTables lista as tabelas da base de origem e da base de destino.
func FetchTables(ctx context.Context, cfg dto.Config) (sourceTables []string, destTables []string, err error) {
	srcConn, err := db.Open(cfg.DatabaseSource)
	if err != nil {
		return nil, nil, fmt.Errorf("opening source db: %w", err)
	}
	defer srcConn.Close()

	sourceTables, err = db.ListTables(ctx, srcConn)
	if err != nil {
		return nil, nil, fmt.Errorf("fetching source tables: %w", err)
	}

	dstConn, err := db.Open(cfg.DatabaseDestination)
	if err != nil {
		return nil, nil, fmt.Errorf("opening destination db: %w", err)
	}
	defer dstConn.Close()

	destTables, err = db.ListTables(ctx, dstConn)
	if err != nil {
		return nil, nil, fmt.Errorf("fetching destination tables: %w", err)
	}

	return sourceTables, destTables, nil
}
