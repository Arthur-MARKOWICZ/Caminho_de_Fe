package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"caminho-de-fe/backend/internal/db"
)

// runReports lista (texto) ou exporta (JSON Lines) os reportes de conteúdo,
// do mais novo para o mais antigo, lendo direto do banco.
func runReports(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (args[0] != "list" && args[0] != "export") {
		fmt.Fprintf(stderr, "uso: reports list|export\n\n%s\n", usage)
		return 2
	}
	sub := args[0]
	fs := flag.NewFlagSet("reports "+sub, flag.ContinueOnError)
	fs.SetOutput(stderr)
	store := dbFlags(fs)
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	sqlDB, err := db.Open(ctx, store())
	if err != nil {
		fmt.Fprintf(stderr, "reports %s: %v\n", sub, err)
		return 1
	}
	defer sqlDB.Close()
	rows, err := db.New(sqlDB).ListContentReports(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "reports %s: %v\n", sub, err)
		return 1
	}

	if sub == "list" && len(rows) == 0 {
		fmt.Fprintln(stdout, "nenhum reporte")
		return 0
	}
	enc := json.NewEncoder(stdout)
	for _, row := range rows {
		email, learner := row.ContactEmail.String, ""
		if row.LearnerID.Valid {
			learner = row.LearnerID.UUID.String()
		}
		at := row.CreatedAt.UTC().Format(time.RFC3339)
		if sub == "export" {
			err = enc.Encode(map[string]any{
				"id": row.ID, "createdAt": at, "kind": row.Kind, "itemId": row.ItemID,
				"problem": row.Problem, "body": row.Body, "email": email, "learnerId": learner,
			})
			if err != nil {
				fmt.Fprintf(stderr, "reports export: %v\n", err)
				return 1
			}
			continue
		}
		fmt.Fprintf(stdout, "%s  %s/%s  %s", at, row.Kind, row.ItemID, row.Problem)
		if email != "" {
			fmt.Fprintf(stdout, "  e-mail: %s", email)
		}
		if learner != "" {
			fmt.Fprintf(stdout, "  conta: %s", learner)
		}
		fmt.Fprintf(stdout, "\n    %s\n", strings.ReplaceAll(row.Body, "\n", "\n    "))
	}
	return 0
}
