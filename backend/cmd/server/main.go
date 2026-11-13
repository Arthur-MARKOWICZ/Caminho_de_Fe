package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/httpapi"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "endereço HTTP de escuta")
	contentDir := flag.String("content", defaultPath("CONTENT_DIR", "content"), "diretório do pacote editorial")
	dbPath := flag.String("db", defaultPath("DB_PATH", "data/caminho-de-fe.sqlite"), "arquivo SQLite do progresso local")
	webDir := flag.String("web", defaultPath("WEB_DIR", "web/dist"), "diretório dos estáticos da SPA")
	flag.Parse()

	rt, err := contentruntime.Load(*contentDir, *dbPath)
	if err != nil {
		log.Fatalf("carregar conteúdo em %s: %v", *contentDir, err)
	}
	defer rt.Close()

	log.Printf("Caminhos da Fé em http://%s (conteúdo: %s; spa: %s; db: %s)", *addr, *contentDir, *webDir, *dbPath)
	if err := http.ListenAndServe(*addr, httpapi.NewRouter(rt, *webDir)); err != nil {
		log.Fatal(err)
	}
}

func defaultPath(envKey, fallback string) string {
	if env := os.Getenv(envKey); env != "" {
		return env
	}
	return filepath.Clean(fallback)
}
