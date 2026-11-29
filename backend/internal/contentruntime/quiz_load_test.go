package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/db/dbtest"
)

const twoQuestionQuiz = `id: qa
questions:
  - id: q1
    type: multiple_choice
    prompt: Onde vive o conteúdo?
    options:
      - id: a
        text: Em arquivos
      - id: b
        text: Num CMS
    answer: a
    explanation: O conteúdo vive em arquivos versionados.
  - id: q2
    type: true_false
    prompt: O MVP precisa de internet.
    answer: false
    explanation: O MVP é offline.
`

// quizFixture builds a package with lesson alpha (quiz qa) and lesson beta (no quiz).
func quizFixture(t *testing.T, quizYAML string) string {
	t.Helper()
	dir := t.TempDir()
	writeLessonFile(t, dir, "alpha", "Alfa", "quiz: qa\n", "Corpo alfa.")
	writeLessonFile(t, dir, "beta", "Beta", "", "Corpo beta.")
	writeCatalogListing(t, dir, "alpha", "beta")
	writeQuizFile(t, dir, "qa", quizYAML)
	return dir
}

func writeQuizFile(t *testing.T, dir, name, content string) {
	t.Helper()
	quizDir := filepath.Join(dir, "quizzes")
	if err := os.MkdirAll(quizDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, "natureza:") {
		content = "natureza: interpretativa\n" + content
	}
	if err := os.WriteFile(filepath.Join(quizDir, name+".yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadLinksLessonToQuiz(t *testing.T) {
	rt := mustLoad(t, quizFixture(t, twoQuestionQuiz))

	alpha, err := rt.GetLesson("alpha")
	if err != nil {
		t.Fatal(err)
	}
	if alpha.QuizID != "qa" {
		t.Errorf("alpha.QuizID = %q, want qa", alpha.QuizID)
	}
	beta, err := rt.GetLesson("beta")
	if err != nil {
		t.Fatal(err)
	}
	if beta.QuizID != "" {
		t.Errorf("beta.QuizID = %q, want empty", beta.QuizID)
	}

	quiz := rt.content().quizzes["qa"]
	if quiz.LessonID != "alpha" || quiz.Pass != 2 || len(quiz.Questions) != 2 {
		t.Fatalf("quiz = %+v, want lesson alpha, pass 2, two questions", quiz)
	}
	if quiz.Questions[0].ID != "q1" || quiz.Questions[1].ID != "q2" {
		t.Errorf("question order = %q, %q", quiz.Questions[0].ID, quiz.Questions[1].ID)
	}
	tf := quiz.Questions[1]
	if len(tf.Options) != 2 || tf.Options[0].ID != "true" || tf.Options[1].ID != "false" || tf.Answer != "false" {
		t.Errorf("true_false normalized = %+v", tf)
	}
}

func TestLoadWithoutQuizzesDirectory(t *testing.T) {
	dir := t.TempDir()
	writeLessonFile(t, dir, "alpha", "Alfa", "", "Corpo.")
	writeCatalogListing(t, dir, "alpha")

	rt := mustLoad(t, dir)
	if len(rt.content().quizzes) != 0 {
		t.Errorf("quizzes = %d, want 0", len(rt.content().quizzes))
	}
}

func TestLoadRejectsInconsistentQuizzes(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T) string
	}{
		{"missing quiz", func(t *testing.T) string {
			dir := t.TempDir()
			writeLessonFile(t, dir, "alpha", "Alfa", "quiz: missing\n", "Corpo.")
			writeCatalogListing(t, dir, "alpha")
			return dir
		}},
		{"orphan quiz", func(t *testing.T) string {
			dir := t.TempDir()
			writeLessonFile(t, dir, "alpha", "Alfa", "", "Corpo.")
			writeCatalogListing(t, dir, "alpha")
			writeQuizFile(t, dir, "qa", twoQuestionQuiz)
			return dir
		}},
		{"two owners", func(t *testing.T) string {
			dir := quizFixture(t, twoQuestionQuiz)
			writeLessonFile(t, dir, "beta", "Beta", "quiz: qa\n", "Corpo beta.")
			return dir
		}},
		{"pass above total", func(t *testing.T) string {
			return quizFixture(t, "pass: 3\n"+twoQuestionQuiz)
		}},
		{"pass zero", func(t *testing.T) string {
			return quizFixture(t, "pass: 0\n"+twoQuestionQuiz)
		}},
		{"answer not an option", func(t *testing.T) string {
			return quizFixture(t, `id: qa
questions:
  - id: q1
    type: multiple_choice
    prompt: P
    options: [{id: a, text: A}, {id: b, text: B}]
    answer: c
    explanation: E
`)
		}},
		{"repeated question id", func(t *testing.T) string {
			return quizFixture(t, `id: qa
questions:
  - {id: q1, type: true_false, prompt: P, answer: true, explanation: E}
  - {id: q1, type: true_false, prompt: P, answer: false, explanation: E}
`)
		}},
		{"repeated option id", func(t *testing.T) string {
			return quizFixture(t, `id: qa
questions:
  - id: q1
    type: multiple_choice
    prompt: P
    options: [{id: a, text: A}, {id: a, text: B}]
    answer: a
    explanation: E
`)
		}},
		{"single option", func(t *testing.T) string {
			return quizFixture(t, `id: qa
questions:
  - id: q1
    type: multiple_choice
    prompt: P
    options: [{id: a, text: A}]
    answer: a
    explanation: E
`)
		}},
		{"unknown type", func(t *testing.T) string {
			return quizFixture(t, `id: qa
questions:
  - {id: q1, type: essay, prompt: P, answer: x, explanation: E}
`)
		}},
		{"true_false with string answer", func(t *testing.T) string {
			return quizFixture(t, `id: qa
questions:
  - {id: q1, type: true_false, prompt: P, answer: "talvez", explanation: E}
`)
		}},
		{"missing explanation", func(t *testing.T) string {
			return quizFixture(t, `id: qa
questions:
  - {id: q1, type: true_false, prompt: P, answer: true}
`)
		}},
		{"unknown key", func(t *testing.T) string {
			return quizFixture(t, `id: qa
questions:
  - {id: q1, type: true_false, prompt: P, answer: true, explantion: E}
`)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := tc.setup(t)
			rt, err := Load(dir, dbtest.Config(t))
			if err == nil {
				_ = rt.Close()
				t.Fatal("Load succeeded, want error")
			}
			if !errors.Is(err, ErrInvalidQuiz) {
				t.Errorf("err = %v, want ErrInvalidQuiz", err)
			}
		})
	}
}
