# Synkgo

![Synkgo Logo](./synkgo-logo-2.png)

**Synkgo** é uma ferramenta de linha de comando (CLI) escrita em Go para copiar e sincronizar tabelas entre dois bancos de dados MySQL com a mesma estrutura — ideal para trazer massas de dados de **produção** para ambientes de **homologação ou desenvolvimento** com segurança, velocidade e anonimização de dados sensíveis (LGPD).

---

## Como funciona

![Synkgo Pipeline](./docs/synkgo-pipeline.jpg)

1. **Validação e Segurança:** Carrega o `synkgo.json` (com suporte a senhas via variáveis de ambiente), valida nomes de tabelas e regras de mascaramento, e exibe um **aviso explícito com confirmação (`y/N`)** antes de limpar qualquer tabela no destino.
2. **Modo `--dry-run`:** Permite simular a operação contando linhas na origem e no destino e listando colunas que serão mascaradas, sem modificar dados.
3. **Execução Assíncrona (Worker Pool):** Copia múltiplas tabelas em paralelo usando goroutines configuráveis (`--workers`), com barra de progresso em tempo real e **retentativas automáticas com backoff exponencial** (`--retries`).
4. **Anonimização (LGPD):** Substitui dados sensíveis (`name`, `company`, `email`, `cpf`, `cnpj`) em memória antes da gravação, gerando **CPFs e CNPJs matematicamente válidos** e preservando `NULL` e a formatação original.
5. **Gravação Otimizada:** Usa conexão dedicada por tabela (isolando `SET FOREIGN_KEY_CHECKS` na sessão) e **Batch Insert** configurável (`--batch-size`), respeitando o limite de placeholders do MySQL.

---

## Instalação

### Requisitos
- **Go 1.24+**
- Acesso a dois bancos **MySQL** (origem e destino) com o mesmo schema nas tabelas selecionadas.

### Compilando a partir do código-fonte

```bash
git clone https://github.com/EnnioSimoes/synkgo.git
cd synkgo
go build -o synkgo .
```

Para instalar no seu `$GOPATH/bin`:

```bash
go install .
```

---

## Passo a passo rápido

### 1. Inicializar a configuração
Você pode criar o arquivo `synkgo.json` de duas formas (sempre com permissão restrita `0600`):

```bash
# Opção A: gerar um template completo com todos os campos (incluindo masking) para editar direto
./synkgo config template
# (ou apenas visualizar o template no terminal: ./synkgo config template --stdout)

# Opção B: assistente interativo no terminal (mascara senhas e permite escolher tabelas)
./synkgo init
```

### 2. Conferir a configuração salva
Exibe origem, destino (com senhas mascaradas como `********`) e tabelas configuradas:

```bash
./synkgo config
```

### 3. Listar ou re-selecionar tabelas
```bash
# Lista tabelas da origem, do destino e as tabelas em comum
./synkgo tables

# Abre o seletor interativo para atualizar as tabelas no synkgo.json
./synkgo tables --select
```

### 4. Simular antes de executar (`--dry-run`)
**Recomendado sempre antes da primeira execução:** mostra quantas linhas existem na origem e no destino e quais colunas serão mascaradas, sem apagar ou gravar nada:

```bash
./synkgo sync --dry-run
```

### 5. Executar a sincronização
```bash
# Modo interativo (exibe aviso de TRUNCATE e pede confirmação y/N)
./synkgo sync --workers 4 --batch-size 500

# Sobrescrevendo tabelas na linha de comando
./synkgo sync --tables clientes,pedidos,vendas --workers 4

# Usando ambientes padronizados (synkgo-dev.json, synkgo-hml.json)
./synkgo config template hml
./synkgo sync dev --dry-run
./synkgo sync hml --workers 4

# Usando outro arquivo de configuração e pulando o prompt (ex.: CI/automação)
./synkgo --config homolog.json sync --workers 4 --yes
```

---

## Configuração (`synkgo.json`)

Exemplo completo de arquivo `synkgo.json`:

```json
{
  "database_source": {
    "host": "127.0.0.1",
    "port": "3306",
    "username": "readonly_user",
    "password": "",
    "database": "database_source"
  },
  "database_destination": {
    "host": "127.0.0.1",
    "port": "3306",
    "username": "dev_user",
    "password": "",
    "database": "database_destination"
  },
  "tables": [
    "clientes",
    "fornecedores",
    "pedidos"
  ],
  "masking": {
    "clientes": {
      "nome": "name",
      "email": "email",
      "cpf": "cpf"
    },
    "fornecedores": {
      "razao_social": "company",
      "cnpj": "cnpj"
    }
  }
}
```

### Regras de Mascaramento (LGPD)

| Regra | O que gera | Exemplo |
| --- | --- | --- |
| `name` | Nome e sobrenome brasileiro plausível | `Mariana Ferreira` |
| `company` | Razão social brasileira plausível | `Horizonte Tecnologia Ltda` |
| `email` | E-mail fictício único no domínio seguro `@example.com` | `lucas.silva.1482@example.com` |
| `cpf` | CPF matematicamente válido (módulo 11), preservando pontuação | `482.193.705-14` ou `48219370514` |
| `cnpj` | CNPJ matematicamente válido (módulo 11), preservando pontuação | `38.914.520/0001-62` ou `38914520000162` |

> Valores `SQL NULL` são sempre preservados como `NULL`.

---

## Variáveis de Ambiente e Boas Práticas de Segurança

Para evitar gravar senhas em disco no `synkgo.json`, deixe `"password": ""` no arquivo e forneça as senhas por variáveis de ambiente:

```bash
export SYNKGO_SOURCE_PASSWORD="senha_origem_somente_leitura"
export SYNKGO_DEST_PASSWORD="senha_destino_dev"

./synkgo sync --dry-run
```

### Checklist de Segurança
- **Use um usuário somente leitura (`SELECT`) na base de origem:** impede qualquer escrita acidental em produção, mesmo se você inverter origem e destino por engano.
- **Nunca versione `synkgo.json`:** o arquivo já está listado no `.gitignore` e é salvo com permissão `0600`.
- **Rode `--dry-run` primeiro:** confira sempre o `host:port/database` de destino exibido no alerta antes de confirmar o `TRUNCATE`.
- **Interrupção segura:** pressionar `Ctrl+C` cancela o `context.Context` e interrompe os workers em andamento de forma limpa.

---

## Referência de Comandos e Flags

### Flags Globais
| Flag | Curta | Padrão | Descrição |
| --- | --- | --- | --- |
| `--env` | `-e` | *(vazio)* | Seleciona o ambiente no padrão `synkgo-<env>.json` (ex.: `--env hml` → `synkgo-hml.json`) |
| `--config` | — | `synkgo.json` | Caminho explícito para um arquivo de configuração JSON |

> Se você não passar `--env` nem `--config` e não existir `synkgo.json`, o Synkgo descobre automaticamente os arquivos `synkgo-*.json` do diretório atual (usa direto se houver 1, ou abre um seletor se houver vários).

### Subcomandos
| Comando | Descrição |
| --- | --- |
| `synkgo init [env]` | Cria o arquivo `synkgo.json` (ou `synkgo-<env>.json`) e seleciona tabelas interativamente |
| `synkgo config [env]` | Exibe a configuração atual (com senhas mascaradas e regras de masking) |
| `synkgo config list` | Lista todos os arquivos `synkgo.json` e `synkgo-*.json` disponíveis no diretório |
| `synkgo config template [env]` | Gera um arquivo completo de exemplo (`-f`/`--force` sobrescreve, `--stdout` apenas exibe) |
| `synkgo tables [env]` | Lista tabelas da origem, destino e correspondentes (`-s`/`--select` para escolher) |
| `synkgo sync [env]` | Executa a cópia assíncrona usando `synkgo.json` ou `synkgo-<env>.json` (ex.: `synkgo sync hml`) |

### Flags do `synkgo sync`
| Flag | Curta | Padrão | Descrição |
| --- | --- | --- | --- |
| `--workers` | `-w` | `4` | Número de goroutines concorrentes |
| `--batch-size` | `-b` | `500` | Quantidade de linhas por `INSERT` em lote |
| `--retries` | `-r` | `3` | Retentativas automáticas por tabela com backoff exponencial |
| `--tables` | `-t` | *(do config)* | Lista de tabelas separadas por vírgula (sobrescreve o JSON) |
| `--dry-run` | — | `false` | Apenas conta linhas e lista máscaras sem alterar o destino |
| `--yes` | `-y` | `false` | Pula o prompt de confirmação `y/N` (para scripts/CI) |

---

## Desenvolvimento e Testes

```bash
# Testes unitários com detector de race condition
go test -race -v ./...

# Análise estática
go vet ./...

# Testes de integração ponta a ponta (requer MySQL rodando via docker-compose)
docker compose up -d
go test -tags=integration -race -v ./internal/engine
```

O repositório conta com esteira de CI em `.github/workflows/ci.yml` executando `go vet`, testes unitários com `-race`, testes de integração em MySQL 8 e build de binários para Linux, macOS e Windows.
