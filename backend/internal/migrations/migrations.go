// Package migrations aplica as migrations SQL versionadas embutidas no binário Go.
// O runner é idempotente, usa lock de sessão do PostgreSQL para evitar concorrência
// e valida checksums SHA-256 para detectar alterações manuais no histórico.
package migrations

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var embedded embed.FS

// advisoryLockKey identifica o lock exclusivo de migrations do DeskMax ("DeskMax").
const advisoryLockKey int64 = 0x004465736b4d6178

var fileNamePattern = regexp.MustCompile(`^(\d{4})_([a-z0-9_]+)\.sql$`)

// Migration representa um arquivo SQL versionado e seu checksum.
type Migration struct {
	Version    string
	Name       string
	SQL        string
	Checksum   string
	Statements []string
}

// Result descreve o resultado da execução de uma migration.
type Result struct {
	Version  string `json:"version"`
	Name     string `json:"name"`
	Checksum string `json:"checksum"`
	Applied  bool   `json:"applied"`
}

// List carrega e valida as migrations embutidas em ordem de versão.
func List() ([]Migration, error) {
	entries, err := fs.ReadDir(embedded, "migrations")
	if err != nil {
		return nil, fmt.Errorf("listar migrations embutidas: %w", err)
	}

	seen := make(map[string]struct{}, len(entries))
	out := make([]Migration, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		match := fileNamePattern.FindStringSubmatch(entry.Name())
		if match == nil {
			return nil, fmt.Errorf("nome de migration inválido: %q", entry.Name())
		}
		version, name := match[1], match[2]
		if _, dup := seen[version]; dup {
			return nil, fmt.Errorf("versão de migration duplicada: %s", version)
		}
		seen[version] = struct{}{}

		raw, err := fs.ReadFile(embedded, path.Join("migrations", entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("ler migration %s: %w", entry.Name(), err)
		}
		sum := sha256.Sum256(raw)
		sqlText := string(raw)
		out = append(out, Migration{
			Version:    version,
			Name:       name,
			SQL:        sqlText,
			Checksum:   hex.EncodeToString(sum[:]),
			Statements: splitStatements(sqlText),
		})
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	if len(out) == 0 {
		return nil, errors.New("nenhuma migration embutida encontrada")
	}
	return out, nil
}

func splitStatements(sqlText string) []string {
	parts := strings.Split(sqlText, "--> statement-breakpoint")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		stmt := strings.TrimSpace(part)
		if stmt != "" {
			out = append(out, stmt)
		}
	}
	return out
}

// Apply garante a tabela de controle, adquire o lock e aplica as migrations
// pendentes em transações individuais. Retorna o estado de todas as migrations.
func Apply(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) ([]Result, error) {
	if pool == nil {
		return nil, errors.New("pool PostgreSQL é obrigatório")
	}
	if logger == nil {
		logger = slog.Default()
	}
	list, err := List()
	if err != nil {
		return nil, err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("adquirir conexão para migrations: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, advisoryLockKey); err != nil {
		return nil, fmt.Errorf("adquirir lock de migrations: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := conn.Exec(unlockCtx, `SELECT pg_advisory_unlock($1)`, advisoryLockKey); err != nil {
			logger.Warn("falha ao liberar lock de migrations", "erro", err)
		}
	}()

	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version varchar(20) PRIMARY KEY,
			name text NOT NULL,
			checksum char(64) NOT NULL,
			applied_at timestamptz NOT NULL DEFAULT now()
		)`); err != nil {
		return nil, fmt.Errorf("criar tabela schema_migrations: %w", err)
	}

	applied, err := loadApplied(ctx, conn)
	if err != nil {
		return nil, err
	}

	results := make([]Result, 0, len(list))
	for _, m := range list {
		res := Result{Version: m.Version, Name: m.Name, Checksum: m.Checksum}
		if stored, ok := applied[m.Version]; ok {
			if strings.TrimSpace(stored) != m.Checksum {
				return results, fmt.Errorf("checksum divergente para migration %s_%s: banco possui %s, esperado %s",
					m.Version, m.Name, strings.TrimSpace(stored), m.Checksum)
			}
			results = append(results, res)
			continue
		}

		if err := applyOne(ctx, conn, m); err != nil {
			return results, err
		}
		res.Applied = true
		results = append(results, res)
		logger.Info("migration aplicada", "versao", m.Version, "nome", m.Name, "checksum", m.Checksum)
	}
	return results, nil
}

func loadApplied(ctx context.Context, conn *pgxpool.Conn) (map[string]string, error) {
	rows, err := conn.Query(ctx, `SELECT version, checksum FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("consultar schema_migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]string)
	for rows.Next() {
		var version, checksum string
		if err := rows.Scan(&version, &checksum); err != nil {
			return nil, fmt.Errorf("ler schema_migrations: %w", err)
		}
		applied[version] = checksum
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar schema_migrations: %w", err)
	}
	return applied, nil
}

func applyOne(ctx context.Context, conn *pgxpool.Conn, m Migration) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("iniciar transação da migration %s: %w", m.Version, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for i, stmt := range m.Statements {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("migration %s_%s falhou no statement %d: %w", m.Version, m.Name, i+1, err)
		}
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO schema_migrations (version, name, checksum) VALUES ($1, $2, $3)`,
		m.Version, m.Name, m.Checksum,
	); err != nil {
		return fmt.Errorf("registrar migration %s: %w", m.Version, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit da migration %s: %w", m.Version, err)
	}
	return nil
}
