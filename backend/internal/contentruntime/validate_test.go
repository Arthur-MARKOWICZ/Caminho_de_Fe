package contentruntime

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// fixtureFS copia o pacote de testes para memória, para cada teste alterar o seu.
func fixtureFS(t *testing.T) fstest.MapFS {
	t.Helper()
	src := os.DirFS(fixtureContentDir(t))
	out := fstest.MapFS{}
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(src, p)
		out[p] = &fstest.MapFile{Data: raw}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func findIssue(t *testing.T, issues []Issue, code, field string) Issue {
	t.Helper()
	for _, i := range issues {
		if i.Code == code && i.Field == field {
			return i
		}
	}
	t.Fatalf("no issue with code %q field %q in %+v", code, field, issues)
	return Issue{}
}

func TestValidatePackageAcceptsFixture(t *testing.T) {
	if issues := ValidatePackage(fixtureFS(t)); len(issues) != 0 {
		t.Fatalf("issues = %+v, want none", issues)
	}
}

func TestValidatePackageDuplicateLessonID(t *testing.T) {
	m := fixtureFS(t)
	m["lessons/copia.md"] = &fstest.MapFile{Data: m["lessons/primeira-licao.md"].Data}
	issues := ValidatePackage(m)
	if len(issues) != 1 {
		t.Fatalf("issues = %+v, want one", issues)
	}
	i := findIssue(t, issues, CodeDuplicateID, "id")
	if !strings.HasPrefix(i.Path, "lessons/") || i.Message == "" {
		t.Errorf("issue = %+v", i)
	}
}

func TestValidatePackageDuplicateQuizID(t *testing.T) {
	m := fixtureFS(t)
	m["quizzes/outro.yaml"] = &fstest.MapFile{Data: m["quizzes/primeira-licao.yaml"].Data}
	findIssue(t, ValidatePackage(m), CodeDuplicateID, "id")
}

func TestValidatePackageBrokenReferences(t *testing.T) {
	// Lição que cita um quiz que não existe no pacote.
	m := fixtureFS(t)
	delete(m, "quizzes/primeira-licao.yaml")
	findIssue(t, ValidatePackage(m), CodeBrokenReference, "quiz")

	// Quiz sem lição.
	m = fixtureFS(t)
	m["lessons/primeira-licao.md"] = &fstest.MapFile{Data: []byte(strings.Replace(string(m["lessons/primeira-licao.md"].Data), "quiz: primeira-licao\n", "", 1))}
	findIssue(t, ValidatePackage(m), CodeOrphanQuiz, "id")

	// Catálogo que lista lição ausente.
	m = fixtureFS(t)
	delete(m, "lessons/explorar-o-catalogo.md")
	findIssue(t, ValidatePackage(m), CodeBrokenReference, "lessons")
}

func TestValidateDocumentFieldErrors(t *testing.T) {
	cases := []struct {
		name, path, body, code, field string
	}{
		{"sem natureza", "lessons/x.md", "---\nid: x\ntitle: X\n---\ncorpo\n", CodeInvalidEditorial, "natureza"},
		{"sem frontmatter", "lessons/x.md", "corpo\n", CodeInvalidFrontmatter, "frontmatter"},
		{"sem titulo", "lessons/x.md", "---\nid: x\nnatureza: historica\n---\ncorpo\n", CodeRequired, "title"},
		{"referencia ruim", "lessons/x.md", "---\nid: x\ntitle: X\nnatureza: historica\nreferencias:\n  - tipo: blog\n    citacao: a\n---\ncorpo\n", CodeInvalidEditorial, "referencias[0].tipo"},
		{"data ruim", "glossary/x.md", "---\nid: x\ntermo: X\nnatureza: historica\ndataPublicacao: ontem\n---\ncorpo\n", CodeInvalidEditorial, "dataPublicacao"},
		{"quiz sem perguntas", "quizzes/x.yaml", "id: x\nnatureza: historica\nquestions: []\n", CodeRequired, "questions"},
		{"nome difere do id", "glossary/x.md", "---\nid: y\ntermo: X\nnatureza: historica\n---\ncorpo\n", CodeIDMismatch, "id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issues := ValidateDocument(tc.path, []byte(tc.body))
			i := findIssue(t, issues, tc.code, tc.field)
			if i.Path != tc.path || !strings.Contains(i.Message, "Detalhe:") {
				t.Errorf("issue = %+v", i)
			}
		})
	}
	if issues := ValidateDocument("lessons/x.md", []byte("---\nid: x\ntitle: X\nnatureza: historica\n---\ncorpo\n")); len(issues) != 0 {
		t.Errorf("valid doc issues = %+v", issues)
	}
}

func TestPublishCriteriaListsEveryMissingEditorialField(t *testing.T) {
	doc := []byte("---\nid: x\ntitle: X\nnatureza: historica\n---\ncorpo\n")
	issues := PublishCriteria("lessons/x.md", doc)
	findIssue(t, issues, CodeReferenceRequired, "referencias")
	findIssue(t, issues, CodeThemeRequired, "classificacaoTematica")
	findIssue(t, issues, CodeDateRequired, "dataPublicacao")
	findIssue(t, issues, CodeDateRequired, "dataUltimaRevisao")

	full := []byte("---\nid: x\ntitle: X\nnatureza: historica\nclassificacaoTematica: historia\ndataPublicacao: 2026-01-02\ndataUltimaRevisao: 2026-01-03\nreferencias:\n  - tipo: catecismo\n    citacao: CIC 1\n---\ncorpo\n")
	if issues := PublishCriteria("lessons/x.md", full); len(issues) != 0 {
		t.Errorf("complete doc issues = %+v", issues)
	}
	if issues := PublishCriteria("catalog.yaml", []byte("trails: []\n")); len(issues) != 0 {
		t.Errorf("catalog has no editorial criteria, got %+v", issues)
	}
}

func TestValidatePublishCombinesPackageAndCriteria(t *testing.T) {
	m := fixtureFS(t)
	// A fixture é rascunho editorial (sem referências): publicar a lição é recusado por campo.
	issues := ValidatePublish(m, "lessons/primeira-licao.md")
	findIssue(t, issues, CodeReferenceRequired, "referencias")
	delete(m, "quizzes/primeira-licao.yaml")
	issues = ValidatePublish(m, "lessons/primeira-licao.md")
	findIssue(t, issues, CodeBrokenReference, "quiz")
	findIssue(t, issues, CodeReferenceRequired, "referencias")
}
