package db

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// ErrMissingURL indica que nenhuma URL do learner store foi configurada.
var ErrMissingURL = errors.New("DATABASE_URL não definida")

const pingTimeout = 5 * time.Second

// Open conecta ao PostgreSQL de cfg, limita o pool e aplica as migrações
// pendentes. Os erros nunca trazem a senha da URL.
func Open(ctx context.Context, cfg Config) (*sql.DB, error) {
	if strings.TrimSpace(cfg.URL) == "" {
		return nil, ErrMissingURL
	}
	where := Redact(cfg.URL)

	sqlDB, err := sql.Open("pgx", cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("abrir learner store %s: %s", where, redactErr(err, cfg.URL))
	}
	maxConns := cfg.maxConns()
	sqlDB.SetMaxOpenConns(maxConns)
	sqlDB.SetMaxIdleConns(min(maxConns, 2))
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("conectar ao learner store %s: %s", where, redactErr(err, cfg.URL))
	}

	provider, err := NewMigrationProvider(sqlDB)
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("preparar migrações: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("migrar learner store %s: %s", where, redactErr(err, cfg.URL))
	}
	return sqlDB, nil
}

// Redact devolve a URL sem a senha, para logs e mensagens de erro.
func Redact(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme == "" {
		return "(URL inválida)"
	}
	return u.Redacted()
}

// redactErr tira a senha do texto de um erro caso o driver repita a URL ou o
// trecho "usuário:senha@". Não substitui a senha solta: uma senha curta
// apareceria dentro de outras palavras da mensagem.
func redactErr(err error, rawURL string) string {
	msg := strings.ReplaceAll(err.Error(), rawURL, Redact(rawURL))
	if u, perr := url.Parse(rawURL); perr == nil && u.User != nil {
		if pw, ok := u.User.Password(); ok && pw != "" {
			msg = strings.ReplaceAll(msg, ":"+pw+"@", ":xxxxx@")
			msg = strings.ReplaceAll(msg, ":"+url.PathEscape(pw)+"@", ":xxxxx@")
		}
	}
	return msg
}

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

// NewMigrationProvider expõe as migrações embutidas para testes e ferramentas.
func NewMigrationProvider(sqlDB *sql.DB) (*goose.Provider, error) {
	return goose.NewProvider(goose.DialectPostgres, sqlDB, mustSub(migrationsFS, "migrations"))
}
