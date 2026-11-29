package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"syscall"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/sqliteimport"

	"golang.org/x/term"
)

// readPassword lê a senha do terminal sem eco. É variável para os testes.
var readPassword = func() (string, error) {
	fd := int(syscall.Stdin)
	if !term.IsTerminal(fd) {
		return "", errors.New("a senha precisa ser digitada num terminal")
	}
	fmt.Fprint(os.Stderr, "Senha da conta (mínimo 10 caracteres): ")
	b, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func runAdmin(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h" || args[0] == "-help") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) == 0 || (args[0] != "promote" && args[0] != "demote") {
		fmt.Fprintf(stderr, "uso: admin promote|demote --email E-MAIL\n\n%s\n", usage)
		return 2
	}
	sub := args[0]
	fs := flag.NewFlagSet("admin "+sub, flag.ContinueOnError)
	fs.SetOutput(stderr)
	email := fs.String("email", "", "e-mail da conta")
	store := dbFlags(fs)
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if *email == "" {
		fmt.Fprintf(stderr, "admin %s: --email é obrigatório\n", sub)
		return 2
	}
	sqlDB, err := db.Open(ctx, store())
	if err != nil {
		fmt.Fprintf(stderr, "admin %s: %v\n", sub, err)
		return 1
	}
	defer sqlDB.Close()

	if sub == "promote" {
		err = auth.Promote(ctx, sqlDB, *email)
	} else {
		err = auth.Demote(ctx, sqlDB, *email)
	}
	if err != nil {
		fmt.Fprintf(stderr, "admin %s: %v\n", sub, err)
		return 1
	}
	if sub == "promote" {
		fmt.Fprintf(stdout, "%s agora é administradora\n", auth.NormalizeEmail(*email))
	} else {
		fmt.Fprintf(stdout, "%s voltou a ser aprendiz\n", auth.NormalizeEmail(*email))
	}
	return 0
}

func runImportSQLite(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("import-sqlite", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", "", "arquivo SQLite antigo (caminhos.db)")
	email := fs.String("email", "", "e-mail da conta que recebe o progresso (criada como admin se não existir)")
	store := dbFlags(fs)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stderr, usage)
		}
		return 2
	}
	if *file == "" || *email == "" {
		fmt.Fprintf(stderr, "import-sqlite: --file e --email são obrigatórios\n\n%s\n", usage)
		return 2
	}
	sqlDB, err := db.Open(ctx, store())
	if err != nil {
		fmt.Fprintf(stderr, "import-sqlite: %v\n", err)
		return 1
	}
	defer sqlDB.Close()

	rep, err := sqliteimport.Import(ctx, sqlDB, sqliteimport.Options{File: *file, Email: *email, ReadPassword: readPassword})
	if err != nil {
		fmt.Fprintf(stderr, "import-sqlite: %v\n", err)
		return 1
	}
	if rep.Created {
		fmt.Fprintf(stdout, "conta administradora %s criada\n", auth.NormalizeEmail(*email))
	}
	fmt.Fprintf(stdout, "importado: %d conclusões, %d tentativas, %d favoritos; XP da conta: %d XP\n",
		rep.Completions, rep.Attempts, rep.Favorites, rep.XP)
	return 0
}
