package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/contentstore"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/httpapi"
)

const usage = `uso:
  server [flags]                               sobe o Caminhos da Fé
  server content seed [--replace | --add-missing] --dir DIR
                                               importa o pacote de conteúdo para o banco
  server content export --dir DIR              exporta o conteúdo publicado para arquivos
  server admin promote --email E-MAIL          torna a conta administradora
  server admin demote --email E-MAIL           devolve a conta ao papel de aprendiz (recusa o último admin)
  server metrics active|completion|quiz        agregados anônimos de uso (--days, --limit, --json; contagens abaixo de 5 saem como <5)
  server import-sqlite --file ARQ --email E-MAIL
                                               copia o progresso do SQLite antigo para a conta (cria a admin; pede a senha no terminal)

Todos usam -database-url ou $DATABASE_URL.`

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

// run despacha o subcomando de args e devolve o código de saída.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "content" {
		return runContent(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "admin" {
		return runAdmin(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "metrics" {
		return runMetrics(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "import-sqlite" {
		return runImportSQLite(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		fmt.Fprintf(stderr, "subcomando desconhecido: %s\n\n%s\n", args[0], usage)
		return 2
	}
	return runServer(ctx, args, stderr)
}

func runServer(ctx context.Context, args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", defaultPath("ADDR", "127.0.0.1:8080"), "endereço HTTP de escuta (padrão: $ADDR ou 127.0.0.1:8080)")
	webDir := fs.String("web", defaultPath("WEB_DIR", "web/dist"), "diretório dos estáticos da SPA")
	insecureCookie := fs.Bool("insecure-cookie", os.Getenv("INSECURE_COOKIE") == "1", "tira o atributo Secure do cookie de sessão (só desenvolvimento local)")
	appOrigin := fs.String("app-origin", os.Getenv("APP_ORIGIN"), "Origin aceita em pedidos que alteram estado, separadas por vírgula (vazio: o host do próprio pedido)")
	baseURLFlag := fs.String("base-url", os.Getenv("PUBLIC_BASE_URL"), "origem pública do site, ex.: https://exemplo.org (canonical, Open Graph e sitemap; vazio: omite essas URLs)")
	store := dbFlags(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	baseURL, err := parseBaseURL(*baseURLFlag)
	if err != nil {
		fmt.Fprintf(stderr, "PUBLIC_BASE_URL/-base-url: %v\n", err)
		return 2
	}
	cfg := store()

	rt, err := openRuntime(ctx, cfg)
	if err != nil {
		fmt.Fprintf(stderr, "iniciar Caminhos da Fé: %v\n", err)
		return 1
	}
	defer rt.Close()

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	defer signal.Stop(hup)
	go watchReload(runCtx, rt, hup, log.Printf)

	log.Printf("Caminhos da Fé em http://%s (conteúdo: banco; spa: %s; db: %s, até %d conexões; SIGHUP recarrega o conteúdo)",
		*addr, *webDir, db.Redact(cfg.URL), cfg.MaxConns)
	queries := db.New(rt.DB())
	authn := auth.New(auth.NewService(queries), auth.NewDBSessions(queries), auth.Config{
		InsecureCookie: *insecureCookie,
		AllowedOrigins: splitList(*appOrigin),
		TrustedProxies: auth.LoopbackProxies(),
	})
	server := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.NewRouterWith(rt, authn, *webDir, httpapi.RouterOptions{PublicBaseURL: baseURL}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stop)

	if err := serveHTTP(server, stop); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	cancelRun()
	return 0
}

// serveHTTP escuta até o servidor falhar ou chegar um sinal de parada; no
// sinal, drena as conexões com Shutdown (~10s) e devolve nil.
func serveHTTP(server *http.Server, stop <-chan os.Signal) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-stop:
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	}
}

// parseBaseURL valida a origem pública (http/https, sem caminho) e a devolve
// sem barra final; vazio é válido e desliga as URLs absolutas.
func parseBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("%q inválida: use só a origem, ex.: https://exemplo.org", raw)
	}
	return u.Scheme + "://" + u.Host, nil
}

// splitList separa uma lista por vírgulas, sem itens vazios.
func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// openRuntime abre o banco e monta o conteúdo publicado nele.
func openRuntime(ctx context.Context, cfg db.Config) (*contentruntime.Runtime, error) {
	sqlDB, err := db.Open(ctx, cfg)
	if err != nil {
		return nil, err
	}
	rt, err := contentruntime.OpenDB(ctx, sqlDB, contentstore.New(sqlDB))
	if err != nil {
		_ = sqlDB.Close()
		if errors.Is(err, contentruntime.ErrNoContent) {
			return nil, errors.New("o banco não tem conteúdo publicado: rode `server content seed --dir content` antes de subir o servidor")
		}
		return nil, fmt.Errorf("conteúdo publicado inválido: %w", err)
	}
	return rt, nil
}

// watchReload recarrega o conteúdo a cada sinal recebido. Um conteúdo
// inválido só é registrado no log; o servidor continua com o anterior.
func watchReload(ctx context.Context, rt *contentruntime.Runtime, sigs <-chan os.Signal, logf func(string, ...any)) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-sigs:
			if !ok {
				return
			}
			if err := rt.Reload(ctx); err != nil {
				logf("recarga do conteúdo recusada (segue o anterior): %v", err)
				continue
			}
			logf("conteúdo recarregado")
		}
	}
}

func runContent(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, "falta o subcomando de content\n\n%s\n", usage)
		return 2
	}
	sub, args := args[0], args[1:]
	fs := flag.NewFlagSet("content "+sub, flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "diretório do pacote de conteúdo")
	replace, addMissing := false, false
	if sub == "seed" {
		fs.BoolVar(&addMissing, "add-missing", false, "só adiciona os documentos que o banco não tem (nada existente é alterado)")
		fs.BoolVar(&replace, "replace", false, "atualiza um banco que já tem conteúdo (versões novas só para o que mudou)")
	}
	store := dbFlags(fs)
	switch sub {
	case "seed", "export":
	default:
		fmt.Fprintf(stderr, "subcomando desconhecido: content %s\n\n%s\n", sub, usage)
		return 2
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *dir == "" {
		fmt.Fprintf(stderr, "content %s: --dir é obrigatório\n", sub)
		return 2
	}

	if replace && addMissing {
		fmt.Fprintln(stderr, "content seed: --replace e --add-missing não podem ser combinadas")
		return 2
	}

	sqlDB, err := db.Open(ctx, store())
	if err != nil {
		fmt.Fprintf(stderr, "content %s: %v\n", sub, err)
		return 1
	}
	defer sqlDB.Close()
	cs := contentstore.New(sqlDB)

	switch {
	case sub == "export":
		err = cs.Export(ctx, *dir)
		if err == nil {
			fmt.Fprintf(stdout, "conteúdo publicado exportado para %s\n", *dir)
		}
	case addMissing:
		var report contentstore.Report
		report, err = cs.AddMissing(ctx, *dir)
		if err == nil {
			fmt.Fprintf(stdout, "adicionados: %d, já existentes: %d\n", report.Added, report.Unchanged)
		}
	case replace:
		var report contentstore.Report
		report, err = cs.Replace(ctx, *dir)
		if err == nil {
			fmt.Fprintf(stdout, "%s\nenvie SIGHUP ao servidor (ou reinicie) para servir o conteúdo novo\n", report)
		}
	default:
		err = cs.Seed(ctx, *dir)
		if err == nil {
			fmt.Fprintf(stdout, "pacote %s importado\n", *dir)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "content %s: %v\n", sub, err)
		return 1
	}
	return 0
}

// dbFlags registra as flags do banco em fs e devolve a configuração final
// depois do Parse.
func dbFlags(fs *flag.FlagSet) func() db.Config {
	// Sem padrão visível: o -h não pode imprimir a senha que estiver em $DATABASE_URL.
	databaseURL := fs.String("database-url", "", "URL do PostgreSQL (padrão: $DATABASE_URL)")
	maxConns := fs.Int("db-max-conns", envInt("DB_MAX_CONNS", db.DefaultMaxConns), "máximo de conexões com o PostgreSQL (padrão: $DB_MAX_CONNS ou 5)")
	return func() db.Config {
		return storeConfig(*databaseURL, os.Getenv("DATABASE_URL"), *maxConns)
	}
}

// storeConfig monta a configuração do banco: a flag -database-url vence a
// variável DATABASE_URL.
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
