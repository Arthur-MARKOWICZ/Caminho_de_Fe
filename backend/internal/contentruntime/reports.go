package contentruntime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"caminho-de-fe/backend/internal/db"

	"github.com/google/uuid"
)

var (
	ErrInvalidReport        = errors.New("invalid report")
	ErrReportTargetNotFound = errors.New("report target not found")
)

const (
	maxReportBody  = 2000
	maxReportEmail = 254
)

// ReportInput é o reporte de um possível erro num conteúdo publicado.
// Email é opcional e é normalizado (minúsculas, sem espaços nas pontas).
type ReportInput struct {
	Kind    string
	ID      string
	Problem string
	Body    string
	Email   string
}

// CreateReport valida o reporte e o alvo no pacote carregado e o grava. Com o
// LearnerID zero (visitante) o reporte fica sem conta.
func (r *Runtime) CreateReport(ctx context.Context, learner LearnerID, in ReportInput) error {
	body := strings.TrimSpace(in.Body)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	switch in.Problem {
	case "doctrinal", "historical", "typo", "other":
	default:
		return fmt.Errorf("create report: problem %q: %w", in.Problem, ErrInvalidReport)
	}
	if body == "" || utf8.RuneCountInString(body) > maxReportBody || strings.ContainsRune(body, 0) {
		return fmt.Errorf("create report: body: %w", ErrInvalidReport)
	}
	if email != "" && !validReportEmail(email) {
		return fmt.Errorf("create report: email: %w", ErrInvalidReport)
	}
	p := r.content()
	found := false
	switch in.Kind {
	case "quiz":
		_, found = p.quizzes[in.ID]
	case "lesson", "library", "glossary", "timeline":
		_, found = p.favoriteTitle(FavoriteKind(in.Kind), in.ID)
	default:
		return fmt.Errorf("create report: kind %q: %w", in.Kind, ErrInvalidReport)
	}
	if !found {
		return fmt.Errorf("create report %s/%s: %w", in.Kind, in.ID, ErrReportTargetNotFound)
	}
	err := r.queries.InsertContentReport(ctx, db.InsertContentReportParams{
		Kind:         in.Kind,
		ItemID:       in.ID,
		Problem:      in.Problem,
		Body:         body,
		ContactEmail: sql.NullString{String: email, Valid: email != ""},
		LearnerID:    uuid.NullUUID{UUID: learner.uuid(), Valid: !learner.IsZero()},
		CreatedAt:    time.Now().UTC().Truncate(time.Microsecond),
	})
	if err != nil {
		return fmt.Errorf("create report %s/%s: %w", in.Kind, in.ID, err)
	}
	return nil
}

func validReportEmail(email string) bool {
	if len(email) > maxReportEmail {
		return false
	}
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}
