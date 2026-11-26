package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/httpapi"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "endereço HTTP de escuta")
	contentDir := flag.String("content", defaultPath("CONTENT_DIR", "content"), "diretório do pacote editorial")
	// Sem padrão visível: o -h não pode imprimir a senha que estiver em $DATABASE_URL.
	databaseURL := flag.String("database-url", "", "URL do PostgreSQL do progresso (padrão: $DATABASE_URL)")
	maxConns := flag.Int("db-max-conns", envInt("DB_MAX_CONNS", db.DefaultMaxConns), "máximo de conexões com o PostgreSQL (padrão: $DB_MAX_CONNS ou 5)")
	webDir := flag.String("web", defaultPath("WEB_DIR", "web/dist"), "diretório dos estáticos da SPA")
	flag.Parse()

	store := storeConfig(*databaseURL, os.Getenv("DATABASE_URL"), *maxConns)
	rt, err := contentruntime.Load(*contentDir, store)
	if err != nil {
		log.Fatalf("iniciar Caminhos da Fé (conteúdo: %s): %v", *contentDir, err)
	}
	defer rt.Close()

	log.Printf("Caminhos da Fé em http://%s (conteúdo: %s; spa: %s; db: %s, até %d conexões)",
		*addr, *contentDir, *webDir, db.Redact(store.URL), *maxConns)
	if err := http.ListenAndServe(*addr, httpapi.NewRouter(rt, *webDir)); err != nil {
		log.Fatal(err)
	}
}

// storeConfig monta a configuração do learner store: a flag -database-url vence
// a variável DATABASE_URL.
func storeConfig(flagURL, envURL string, maxConns int) db.Config {
	url := envURL
	if flagURL != "" {
		url = flagURL
	}
	return db.Config{URL: url, MaxConns: maxConns}
}

func defaultPath(envKey, fallback string) string {
	if env := os.Getenv(envKey); env != "" {
		return env
	}
	return filepath.Clean(fallback)
}

func envInt(envKey string, fallback int) int {
	if env := os.Getenv(envKey); env != "" {
		if n, err := strconv.Atoi(env); err == nil {
			return n
		}
		log.Fatalf("%s inválido: %q (esperado um número inteiro)", envKey, env)
	}
	return fallback
}
