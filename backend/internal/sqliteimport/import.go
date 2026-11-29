// Package sqliteimport copia o progresso do SQLite antigo (uso local, sem
// contas) para uma conta do PostgreSQL. É o único código que usa o driver SQLite.
package sqliteimport

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"time"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

// Options diz o que importar e para quem.
type Options struct {
	File  string
	Email string
	// ReadPassword só é chamada quando a conta ainda não existe.
	ReadPassword func() (string, error)
}

// Report conta o que esta execução gravou de novo.
type Report struct {
	Created     bool
	Completions int
	Attempts    int
	Favorites   int
	XP          int
}

type attempt struct {
	quizID, lessonID    string
	correct, total, pas int64
	passed              bool
	submittedAt         time.Time
	answers             []answer
}

type answer struct {
	question, chosen, correctOpt string
	isCorrect                    bool
}

type legacy struct {
	completions map[string]time.Time
	favorites   []favorite
	attempts    []attempt
	activity    *activity
}

type favorite struct {
	kind, item string
	at         time.Time
}

type activity struct {
	trail, course, module, lesson string
	at                            time.Time
}

// Import copia o SQLite de opts.File para a conta opts.Email numa transação.
// Conclusões, favoritos e tentativas já presentes não são duplicados, e o XP é
// recalculado pelas regras atuais.
func Import(ctx context.Context, pg *sql.DB, opts Options) (Report, error) {
	email := auth.NormalizeEmail(opts.Email)
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return Report{}, auth.ErrInvalidEmail
	}
	data, err := readLegacy(ctx, opts.File)
	if err != nil {
		return Report{}, err
	}

	tx, err := pg.BeginTx(ctx, nil)
	if err != nil {
		return Report{}, fmt.Errorf("iniciar transação: %w", err)
	}
	defer tx.Rollback()

	var rep Report
	var id uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM learner WHERE email = $1`, email).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		hash, herr := newPasswordHash(opts)
		if herr != nil {
			return Report{}, herr
		}
		if err = tx.QueryRowContext(ctx, `INSERT INTO learner (email, password_hash, role) VALUES ($1, $2, 'admin') RETURNING id`, email, hash).Scan(&id); err != nil {
			return Report{}, fmt.Errorf("criar conta: %w", err)
		}
		rep.Created = true
	} else if err != nil {
		return Report{}, fmt.Errorf("ler conta: %w", err)
	}

	if err := write(ctx, tx, id, data, &rep); err != nil {
		return Report{}, err
	}
	learner := contentruntime.LearnerID(id)
	if err := contentruntime.RecomputeXP(ctx, tx, learner); err != nil {
		return Report{}, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(xp), 0)::bigint FROM xp_event WHERE learner_id = $1`, id).Scan(&rep.XP); err != nil {
		return Report{}, fmt.Errorf("somar xp: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Report{}, fmt.Errorf("gravar importação: %w", err)
	}
	return rep, nil
}

func newPasswordHash(opts Options) (string, error) {
	if opts.ReadPassword == nil {
		return "", errors.New("senha não informada")
	}
	password, err := opts.ReadPassword()
	if err != nil {
		return "", fmt.Errorf("ler senha: %w", err)
	}
	return auth.HashPassword(password)
}

func write(ctx context.Context, tx *sql.Tx, id uuid.UUID, d legacy, rep *Report) error {
	for lesson, at := range d.completions {
		res, err := tx.ExecContext(ctx, `INSERT INTO lesson_completion (learner_id, lesson_id, completed_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, id, lesson, at)
		if err != nil {
			return fmt.Errorf("copiar conclusão %s: %w", lesson, err)
		}
		n, _ := res.RowsAffected()
		rep.Completions += int(n)
	}
	for _, f := range d.favorites {
		res, err := tx.ExecContext(ctx, `INSERT INTO favorite (learner_id, kind, item_id, added_at) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, id, f.kind, f.item, f.at)
		if err != nil {
			return fmt.Errorf("copiar favorito %s/%s: %w", f.kind, f.item, err)
		}
		n, _ := res.RowsAffected()
		rep.Favorites += int(n)
	}
	if a := d.activity; a != nil {
		// Mantém a atividade mais recente se a conta já tinha uma.
		if _, err := tx.ExecContext(ctx, `INSERT INTO last_activity (learner_id, trail_id, course_id, module_id, lesson_id, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (learner_id) DO UPDATE SET trail_id = EXCLUDED.trail_id, course_id = EXCLUDED.course_id,
				module_id = EXCLUDED.module_id, lesson_id = EXCLUDED.lesson_id, updated_at = EXCLUDED.updated_at
			WHERE last_activity.updated_at < EXCLUDED.updated_at`,
			id, a.trail, a.course, a.module, a.lesson, a.at); err != nil {
			return fmt.Errorf("copiar última atividade: %w", err)
		}
	}
	for _, a := range d.attempts {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM quiz_attempt WHERE learner_id = $1 AND quiz_id = $2 AND lesson_id = $3
			AND correct = $4 AND total = $5 AND submitted_at = $6)`, id, a.quizID, a.lessonID, a.correct, a.total, a.submittedAt).Scan(&exists); err != nil {
			return fmt.Errorf("conferir tentativa de %s: %w", a.quizID, err)
		}
		if exists {
			continue
		}
		var attemptID int64
		if err := tx.QueryRowContext(ctx, `INSERT INTO quiz_attempt (learner_id, quiz_id, lesson_id, correct, total, pass, passed, submitted_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
			id, a.quizID, a.lessonID, a.correct, a.total, a.pas, a.passed, a.submittedAt).Scan(&attemptID); err != nil {
			return fmt.Errorf("copiar tentativa de %s: %w", a.quizID, err)
		}
		for _, an := range a.answers {
			if _, err := tx.ExecContext(ctx, `INSERT INTO quiz_attempt_answer (attempt_id, question_id, chosen_option_id, correct_option_id, is_correct)
				VALUES ($1, $2, $3, $4, $5)`, attemptID, an.question, an.chosen, an.correctOpt, an.isCorrect); err != nil {
				return fmt.Errorf("copiar resposta %s: %w", an.question, err)
			}
		}
		rep.Attempts++
	}
	return nil
}

// readLegacy lê o SQLite inteiro em memória, só leitura, antes de tocar no PostgreSQL.
func readLegacy(ctx context.Context, file string) (legacy, error) {
	if _, err := os.Stat(file); err != nil {
		return legacy{}, fmt.Errorf("arquivo SQLite: %w", err)
	}
	lite, err := sql.Open("sqlite", "file:"+file+"?mode=ro")
	if err != nil {
		return legacy{}, fmt.Errorf("abrir %s: %w", file, err)
	}
	defer lite.Close()

	d := legacy{completions: map[string]time.Time{}}
	if err := eachRow(ctx, lite, `SELECT lesson_id, completed_at FROM lesson_completion`, func(r *sql.Rows) error {
		var lesson, at string
		if err := r.Scan(&lesson, &at); err != nil {
			return err
		}
		t, err := parseTime(at)
		d.completions[lesson] = t
		return err
	}); err != nil {
		return legacy{}, fmt.Errorf("ler conclusões: %w", err)
	}
	if err := eachRow(ctx, lite, `SELECT kind, item_id, added_at FROM favorite ORDER BY added_at`, func(r *sql.Rows) error {
		var f favorite
		var at string
		if err := r.Scan(&f.kind, &f.item, &at); err != nil {
			return err
		}
		var err error
		f.at, err = parseTime(at)
		d.favorites = append(d.favorites, f)
		return err
	}); err != nil {
		return legacy{}, fmt.Errorf("ler favoritos: %w", err)
	}
	if err := eachRow(ctx, lite, `SELECT trail_id, course_id, module_id, lesson_id, updated_at FROM last_activity WHERE id = 1`, func(r *sql.Rows) error {
		var a activity
		var at string
		if err := r.Scan(&a.trail, &a.course, &a.module, &a.lesson, &at); err != nil {
			return err
		}
		var err error
		a.at, err = parseTime(at)
		d.activity = &a
		return err
	}); err != nil {
		return legacy{}, fmt.Errorf("ler última atividade: %w", err)
	}

	ids := map[int64]int{}
	var order []int64
	if err := eachRow(ctx, lite, `SELECT id, quiz_id, lesson_id, correct, total, pass, passed, submitted_at FROM quiz_attempt ORDER BY id`, func(r *sql.Rows) error {
		var a attempt
		var id int64
		var passed int64
		var at string
		if err := r.Scan(&id, &a.quizID, &a.lessonID, &a.correct, &a.total, &a.pas, &passed, &at); err != nil {
			return err
		}
		a.passed = passed != 0
		var err error
		a.submittedAt, err = parseTime(at)
		ids[id] = len(d.attempts)
		order = append(order, id)
		d.attempts = append(d.attempts, a)
		return err
	}); err != nil {
		return legacy{}, fmt.Errorf("ler tentativas: %w", err)
	}
	if err := eachRow(ctx, lite, `SELECT attempt_id, question_id, chosen_option_id, correct_option_id, is_correct FROM quiz_attempt_answer ORDER BY attempt_id, question_id`, func(r *sql.Rows) error {
		var attemptID, ok int64
		var an answer
		if err := r.Scan(&attemptID, &an.question, &an.chosen, &an.correctOpt, &ok); err != nil {
			return err
		}
		an.isCorrect = ok != 0
		if i, found := ids[attemptID]; found {
			d.attempts[i].answers = append(d.attempts[i].answers, an)
		}
		return nil
	}); err != nil {
		return legacy{}, fmt.Errorf("ler respostas: %w", err)
	}
	return d, nil
}

func eachRow(ctx context.Context, conn *sql.DB, query string, fn func(*sql.Rows) error) error {
	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// parseTime lê os carimbos do SQLite antigo (RFC 3339, com ou sem fração).
func parseTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("data inválida %q", s)
}
