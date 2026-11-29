package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"caminho-de-fe/backend/internal/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrInvalidEmail       = errors.New("e-mail inválido")
	ErrEmailTaken         = errors.New("e-mail já cadastrado")
	ErrInvalidCredentials = errors.New("e-mail ou senha incorretos")
)

// Papéis de uma conta.
const (
	RoleLearner = "learner"
	RoleAdmin   = "admin"
)

// Account é a conta como a API a expõe (sem o hash da senha).
type Account struct {
	ID    uuid.UUID
	Email string
	Role  string
}

// Service cria contas e confere credenciais.
type Service struct {
	q *db.Queries
}

func NewService(q *db.Queries) *Service { return &Service{q: q} }

// NormalizeEmail apara e passa para minúsculas.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validEmail(email string) bool {
	if email == "" || len(email) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email && strings.Contains(email, "@")
}

// Register cria uma conta de aprendiz. O papel é sempre learner.
func (s *Service) Register(ctx context.Context, email, password string) (Account, error) {
	email = NormalizeEmail(email)
	if !validEmail(email) {
		return Account{}, ErrInvalidEmail
	}
	hash, err := HashPassword(password)
	if err != nil {
		return Account{}, err
	}
	row, err := s.q.CreateLearner(ctx, db.CreateLearnerParams{Email: email, PasswordHash: hash})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Account{}, ErrEmailTaken
	}
	if err != nil {
		return Account{}, fmt.Errorf("criar conta: %w", err)
	}
	return toAccount(row), nil
}

// Login confere e-mail e senha. E-mail inexistente e senha errada dão o mesmo
// erro, e o tempo gasto é parecido nos dois casos.
func (s *Service) Login(ctx context.Context, email, password string) (Account, error) {
	row, err := s.q.GetLearnerByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, sql.ErrNoRows) {
		CheckDummyPassword(password)
		return Account{}, ErrInvalidCredentials
	}
	if err != nil {
		return Account{}, fmt.Errorf("ler conta: %w", err)
	}
	if !CheckPassword(row.PasswordHash, password) {
		return Account{}, ErrInvalidCredentials
	}
	return toAccount(row), nil
}

// Account lê a conta pelo id, com o papel atual do banco. É o ponto de
// extensão para o middleware requireAdmin.
func (s *Service) Account(ctx context.Context, id uuid.UUID) (Account, error) {
	row, err := s.q.GetLearnerByID(ctx, id)
	if err != nil {
		return Account{}, err
	}
	return toAccount(row), nil
}

func toAccount(row db.Learner) Account {
	return Account{ID: row.ID, Email: row.Email, Role: row.Role}
}
