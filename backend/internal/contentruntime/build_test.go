package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildFixtureWithoutLearnerStore(t *testing.T) {
	pkg, err := Build(os.DirFS(fixtureContentDir(t)))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(pkg.lessons) == 0 || len(pkg.catalog.Trails) == 0 {
		t.Fatalf("Build returned an empty package: %d lessons, %d trails", len(pkg.lessons), len(pkg.catalog.Trails))
	}
}

func TestBuildMissingQuizKeepsSentinelAndRelativePath(t *testing.T) {
	dir := quizFixture(t, twoQuestionQuiz)
	if err := os.Remove(filepath.Join(dir, "quizzes", "qa.yaml")); err != nil {
		t.Fatal(err)
	}

	_, err := Build(os.DirFS(dir))
	if !errors.Is(err, ErrInvalidQuiz) {
		t.Fatalf("err = %v, want ErrInvalidQuiz", err)
	}
	if strings.Contains(err.Error(), dir) {
		t.Errorf("error %q cites the absolute directory; want package paths only", err)
	}
}

func TestBuildErrorCitesPackagePath(t *testing.T) {
	dir := quizFixture(t, "id: qa\nquestions: []\n")

	_, err := Build(os.DirFS(dir))
	if !errors.Is(err, ErrInvalidQuiz) {
		t.Fatalf("err = %v, want ErrInvalidQuiz", err)
	}
	if !strings.Contains(err.Error(), "quizzes/qa.yaml") {
		t.Errorf("error %q does not cite quizzes/qa.yaml", err)
	}
}
