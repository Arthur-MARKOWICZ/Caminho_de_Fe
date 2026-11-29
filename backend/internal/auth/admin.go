package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

var (
	ErrAccountNotFound = errors.New("conta não encontrada")
	ErrNotAdmin        = errors.New("a conta não é administradora")
	ErrLastAdmin       = errors.New("não é possível rebaixar o último administrador")
)

// RequireAdmin deixa passar só contas admin: 401 auth_required sem sessão e 403
// forbidden para quem não é admin. O papel é lido do banco a cada pedido, então
// um rebaixamento vale no pedido seguinte. Vai depois de Identify.
func (a *Auth) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := LearnerFrom(r.Context())
		if !ok {
			WriteError(w, http.StatusUnauthorized, "auth_required")
			return
		}
		acc, err := a.Service.Account(r.Context(), id)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			WriteError(w, http.StatusUnauthorized, "auth_required")
			return
		case err != nil:
			WriteError(w, http.StatusInternalServerError, "internal_error")
			return
		case acc.Role != RoleAdmin:
			WriteError(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Promote torna a conta admin. Promover quem já é admin não muda nada.
func Promote(ctx context.Context, sqlDB *sql.DB, email string) error {
	res, err := sqlDB.ExecContext(ctx, `UPDATE learner SET role = 'admin' WHERE email = $1`, NormalizeEmail(email))
	if err != nil {
		return fmt.Errorf("promover: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrAccountNotFound
	}
	return nil
}

// Demote devolve a conta ao papel learner, recusando o último admin. A
// transação trava as linhas de admin antes de contá-los, então dois rebaixamentos
// simultâneos não deixam o sistema sem admin.
func Demote(ctx context.Context, sqlDB *sql.DB, email string) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("rebaixar: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `SELECT id FROM learner WHERE role = 'admin' ORDER BY id FOR UPDATE`)
	if err != nil {
		return fmt.Errorf("travar administradores: %w", err)
	}
	var admins []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("travar administradores: %w", err)
		}
		admins = append(admins, id)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := rows.Err(); err != nil {
		return err
	}

	var target uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM learner WHERE email = $1`, NormalizeEmail(email)).Scan(&target)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAccountNotFound
	}
	if err != nil {
		return fmt.Errorf("ler conta: %w", err)
	}
	isAdmin := false
	for _, id := range admins {
		isAdmin = isAdmin || id == target
	}
	switch {
	case !isAdmin:
		return ErrNotAdmin
	case len(admins) <= 1:
		return ErrLastAdmin
	}
	if _, err := tx.ExecContext(ctx, `UPDATE learner SET role = 'learner' WHERE id = $1`, target); err != nil {
		return fmt.Errorf("rebaixar: %w", err)
	}
	return tx.Commit()
}
