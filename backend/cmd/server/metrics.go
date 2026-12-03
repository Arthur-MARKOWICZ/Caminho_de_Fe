package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/contentstore"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/metrics"
)

const metricsUsage = "uso: metrics active|completion|quiz [--days N] [--limit N] [--json]"

// runMetrics imprime agregados anônimos de uso, só leitura. "active" conta só
// quem concluiu lição ou enviou quiz: quem apenas lê não aparece.
func runMetrics(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (args[0] != "active" && args[0] != "completion" && args[0] != "quiz") {
		fmt.Fprintf(stderr, "%s\n\n%s\n", metricsUsage, usage)
		return 2
	}
	sub := args[0]
	fs := flag.NewFlagSet("metrics "+sub, flag.ContinueOnError)
	fs.SetOutput(stderr)
	days := fs.Int("days", 30, "janela em dias, contando hoje (só active; conta quem concluiu lição ou enviou quiz, não quem só leu)")
	limit := fs.Int("limit", 20, "máximo de questões (só quiz)")
	asJSON := fs.Bool("json", false, "emite JSON em vez de texto")
	store := dbFlags(fs)
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if *days < 1 || *days > metrics.MaxDays || *limit < 1 {
		fmt.Fprintf(stderr, "metrics %s: --days (até 36500) e --limit devem ser maiores que zero\n", sub)
		return 2
	}
	sqlDB, err := db.Open(ctx, store())
	if err != nil {
		fmt.Fprintf(stderr, "metrics %s: %v\n", sub, err)
		return 1
	}
	defer sqlDB.Close()

	var data any
	switch sub {
	case "active":
		data, err = activeData(ctx, sqlDB, *days)
	case "completion":
		data, err = completionData(ctx, sqlDB)
	default:
		data, err = quizData(ctx, sqlDB, *limit)
	}
	if err != nil {
		fmt.Fprintf(stderr, "metrics %s: %v\n", sub, err)
		return 1
	}
	if data == nil {
		fmt.Fprintln(stdout, "sem dados")
		return 0
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		err = enc.Encode(data)
	} else {
		err = writeMetricsText(stdout, data)
	}
	if err != nil {
		fmt.Fprintf(stderr, "metrics %s: %v\n", sub, err)
		return 1
	}
	return 0
}

// Cada *Data devolve nil (interface vazia) quando não há dados.

func activeData(ctx context.Context, sqlDB *sql.DB, days int) (any, error) {
	out, err := metrics.Active(ctx, sqlDB, days)
	if err != nil || len(out) == 0 {
		return nil, err
	}
	return out, nil
}

func completionData(ctx context.Context, sqlDB *sql.DB) (any, error) {
	out, err := metrics.Completion(ctx, sqlDB, func(ctx context.Context) (map[string]string, error) {
		// O conteúdo só é carregado quando há conclusões a mapear.
		rt, err := contentruntime.OpenDB(ctx, sqlDB, contentstore.New(sqlDB))
		if err != nil {
			if errors.Is(err, contentruntime.ErrNoContent) {
				return nil, errors.New("o banco não tem conteúdo publicado para ligar lições a trilhas")
			}
			return nil, err
		}
		return rt.LessonPaths(), nil
	})
	if err != nil || len(out) == 0 {
		return nil, err
	}
	return out, nil
}

func quizData(ctx context.Context, sqlDB *sql.DB, limit int) (any, error) {
	out, err := metrics.Quiz(ctx, sqlDB, limit)
	if err != nil || len(out) == 0 {
		return nil, err
	}
	return out, nil
}

func pct(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", *v*100)
}

func writeMetricsText(w io.Writer, data any) error {
	var b strings.Builder
	switch rows := data.(type) {
	case []metrics.ActiveDay:
		for _, r := range rows {
			fmt.Fprintf(&b, "%s  %s aprendizes\n", r.Day, r.Active)
		}
	case []metrics.Trail:
		for _, t := range rows {
			fmt.Fprintf(&b, "%s  iniciaram %s  concluíram %s  taxa %s\n", t.Trail, t.Started, t.Completed, pct(t.Rate))
			for _, l := range t.Lessons {
				fmt.Fprintf(&b, "    %s  %s conclusões\n", l.Lesson, l.Completed)
			}
		}
	case []metrics.Question:
		for _, q := range rows {
			fmt.Fprintf(&b, "%s/%s  respostas %s  erro %s\n", q.Quiz, q.Question, q.Answers, pct(q.WrongRate))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}
