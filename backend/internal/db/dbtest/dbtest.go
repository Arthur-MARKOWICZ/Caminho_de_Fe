// Package dbtest dá a cada teste um learner store PostgreSQL isolado: um schema
// próprio no banco de TEST_DATABASE_URL, apagado ao fim do teste.
package dbtest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/db"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// EnvVar é a variável com a URL do Postgres usado pelos testes.
const EnvVar = "TEST_DATABASE_URL"

// MissingMessage explica como preparar o banco quando EnvVar não está definida.
const MissingMessage = EnvVar + " não definida: suba o banco com `docker compose up -d postgres` e exporte " +
	EnvVar + "=postgres://caminhos:caminhos@127.0.0.1:5433/caminhos (ou rode com -short para pular os testes que usam banco)"

// Config cria um schema novo e devolve a configuração que aponta para ele.
// Sem TEST_DATABASE_URL, pula o teste com -short e falha nos outros casos.
func Config(t testing.TB) db.Config {
	t.Helper()
	return configFor(t, os.Getenv(EnvVar), testing.Short())
}

func configFor(t testing.TB, base string, short bool) db.Config {
	t.Helper()
	if base == "" {
		if short {
			t.Skip(MissingMessage)
		} else {
			t.Fatal(MissingMessage)
		}
		return db.Config{}
	}

	schema := "t_" + randomHex(t)
	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatalf("dbtest: abrir %s: %v", EnvVar, err)
	}
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := admin.ExecContext(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatalf("dbtest: criar schema %s: %v", schema, err)
	}
	t.Cleanup(func() { dropSchema(t, base, schema) })

	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("dbtest: %s inválida: %v", EnvVar, err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return db.Config{URL: u.String(), MaxConns: 4}
}

func dropSchema(t testing.TB, base, schema string) {
	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Errorf("dbtest: abrir para limpar %s: %v", schema, err)
		return
	}
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := admin.ExecContext(ctx, `DROP SCHEMA IF EXISTS `+schema+` CASCADE`); err != nil {
		t.Errorf("dbtest: apagar schema %s: %v", schema, err)
	}
}

func randomHex(t testing.TB) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("dbtest: gerar nome do schema: %v", err)
	}
	return hex.EncodeToString(b)
}
