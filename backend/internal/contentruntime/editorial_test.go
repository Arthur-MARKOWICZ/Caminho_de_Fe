package contentruntime

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/db/dbtest"

	"gopkg.in/yaml.v3"
)

const completeEditorialYAML = `natureza: historica
referencias:
  - tipo: catecismo
    citacao: "§1213"
    url: https://www.vatican.va/archive/cathechism_po/index_new/prima-pagina-cic_po.html
  - tipo: biblia
    citacao: Mt 28,19
responsavelEditorial: Equipe editorial
classificacaoTematica: Sacramentos
dataPublicacao: 2026-05-01
dataUltimaRevisao: 2026-06-10
`

func decodeEditorial(t *testing.T, src string) (Editorial, error) {
	t.Helper()
	var fm editorialFrontmatter
	if err := yaml.Unmarshal([]byte(src), &fm); err != nil {
		t.Fatalf("yaml: %v", err)
	}
	return parseEditorial(fm)
}

func TestParseEditorialCompleteIsPublished(t *testing.T) {
	ed, err := decodeEditorial(t, completeEditorialYAML)
	if err != nil {
		t.Fatal(err)
	}
	if ed.Nature != NatureHistorical || ed.Status != EditorialPublished {
		t.Errorf("nature/status = %q/%q, want historica/published", ed.Nature, ed.Status)
	}
	if ed.Editor != "Equipe editorial" || ed.Theme != "Sacramentos" {
		t.Errorf("editor/theme = %q/%q", ed.Editor, ed.Theme)
	}
	if ed.PublishedOn != "2026-05-01" || ed.LastReviewedOn != "2026-06-10" {
		t.Errorf("dates = %q/%q", ed.PublishedOn, ed.LastReviewedOn)
	}
	want := []Reference{
		{Kind: "catecismo", Citation: "§1213", URL: "https://www.vatican.va/archive/cathechism_po/index_new/prima-pagina-cic_po.html"},
		{Kind: "biblia", Citation: "Mt 28,19"},
	}
	if len(ed.References) != len(want) {
		t.Fatalf("references = %+v", ed.References)
	}
	for i := range want {
		if ed.References[i] != want[i] {
			t.Errorf("references[%d] = %+v, want %+v", i, ed.References[i], want[i])
		}
	}
}

func TestParseEditorialStatus(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"only nature", "natureza: interpretativa\n", EditorialDraft},
		{"no references", `natureza: doutrinaria
responsavelEditorial: E
classificacaoTematica: T
dataPublicacao: 2026-01-01
dataUltimaRevisao: 2026-01-02
`, EditorialDraft},
		{"no review date", `natureza: doutrinaria
referencias: [{tipo: catecismo, citacao: "§1"}]
responsavelEditorial: E
classificacaoTematica: T
dataPublicacao: 2026-01-01
`, EditorialDraft},
		{"complete", completeEditorialYAML, EditorialPublished},
		{"no editor", `natureza: doutrinaria
referencias: [{tipo: catecismo, citacao: "§1"}]
classificacaoTematica: T
dataPublicacao: 2026-01-01
dataUltimaRevisao: 2026-01-02
`, EditorialPublished},
		{"no theme", `natureza: doutrinaria
referencias: [{tipo: catecismo, citacao: "§1"}]
responsavelEditorial: E
dataPublicacao: 2026-01-01
dataUltimaRevisao: 2026-01-02
`, EditorialDraft},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ed, err := decodeEditorial(t, tc.src)
			if err != nil {
				t.Fatal(err)
			}
			if ed.Status != tc.want {
				t.Errorf("status = %q, want %q", ed.Status, tc.want)
			}
			if tc.name == "no editor" && ed.Editor != "" {
				t.Errorf("editor = %q, want empty", ed.Editor)
			}
		})
	}
}

func TestParseEditorialOnlyNatureHasNoOptionalFields(t *testing.T) {
	ed, err := decodeEditorial(t, "natureza: interpretativa\n")
	if err != nil {
		t.Fatal(err)
	}
	if ed.Editor != "" || ed.Theme != "" || ed.PublishedOn != "" || ed.LastReviewedOn != "" {
		t.Errorf("optional fields = %+v, want empty", ed)
	}
	if ed.References == nil || len(ed.References) != 0 {
		t.Errorf("references = %#v, want empty non-nil slice", ed.References)
	}
}

func TestParseEditorialRejectsInvalidMetadata(t *testing.T) {
	cases := map[string]string{
		"missing nature":     "responsavelEditorial: E\n",
		"unknown nature":     "natureza: devocional\n",
		"unknown kind":       "natureza: historica\nreferencias: [{tipo: blog, citacao: x}]\n",
		"empty citation":     "natureza: historica\nreferencias: [{tipo: catecismo, citacao: \"\"}]\n",
		"relative url":       "natureza: historica\nreferencias: [{tipo: catecismo, citacao: x, url: vatican.va/archive}]\n",
		"non-http url":       "natureza: historica\nreferencias: [{tipo: catecismo, citacao: x, url: \"ftp://vatican.va/a\"}]\n",
		"impossible date":    "natureza: historica\ndataPublicacao: 2026-02-30\n",
		"malformed date":     "natureza: historica\ndataUltimaRevisao: 10/05/2026\n",
		"review before pub.": "natureza: historica\ndataPublicacao: 2026-05-10\ndataUltimaRevisao: 2026-05-01\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := decodeEditorial(t, src)
			if !errors.Is(err, ErrInvalidEditorial) {
				t.Fatalf("err = %v, want ErrInvalidEditorial", err)
			}
		})
	}
}

// loadErr loads dir and returns the error, failing the test on success.
func loadErr(t *testing.T, dir string) error {
	t.Helper()
	rt, err := Load(dir, dbtest.Config(t))
	if err == nil {
		_ = rt.Close()
		t.Fatal("Load succeeded, want error")
	}
	return err
}

func assertPublishedComplete(t *testing.T, ed Editorial) {
	t.Helper()
	if ed.Status != EditorialPublished || ed.Nature != NatureHistorical {
		t.Errorf("status/nature = %q/%q, want published/historica", ed.Status, ed.Nature)
	}
	if len(ed.References) != 2 || ed.References[0].Kind != "catecismo" || ed.References[1].Citation != "Mt 28,19" {
		t.Errorf("references = %+v", ed.References)
	}
	if ed.Editor == "" || ed.Theme == "" || ed.PublishedOn != "2026-05-01" || ed.LastReviewedOn != "2026-06-10" {
		t.Errorf("revision fields = %+v", ed)
	}
}

func TestLessonExposesEditorialThroughSeam(t *testing.T) {
	dir := t.TempDir()
	writeLessonFile(t, dir, "completa", "Completa", completeEditorialYAML, "Corpo.")
	writeLessonFile(t, dir, "rascunho", "Rascunho", "natureza: doutrinaria\n", "Corpo.")
	writeCatalogListing(t, dir, "completa", "rascunho")
	rt := mustLoad(t, dir)

	full, err := rt.GetLesson("completa")
	if err != nil {
		t.Fatal(err)
	}
	assertPublishedComplete(t, full.Editorial)

	draft, err := rt.GetLesson("rascunho")
	if err != nil {
		t.Fatal(err)
	}
	if draft.Editorial.Status != EditorialDraft || draft.Editorial.Nature != NatureDoctrinal || draft.BodyMarkdown == "" {
		t.Errorf("draft lesson = %+v", draft)
	}
}

func TestLessonWithoutNatureFailsNamingFile(t *testing.T) {
	dir := t.TempDir()
	writeFileAt(t, filepath.Join(dir, "lessons", "sem-natureza.md"), "---\nid: sem-natureza\ntitle: X\n---\n\nCorpo.\n")
	writeCatalogListing(t, dir, "sem-natureza")
	err := loadErr(t, dir)
	if !errors.Is(err, ErrInvalidEditorial) {
		t.Errorf("err = %v, want ErrInvalidEditorial", err)
	}
	if !strings.Contains(err.Error(), "sem-natureza.md") || !strings.Contains(err.Error(), "natureza") {
		t.Errorf("err = %v, want file and field named", err)
	}
}

func TestLibraryEntryExposesEditorial(t *testing.T) {
	dir := basePackage(t)
	lib := filepath.Join(dir, "library")
	writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories)
	writeFileAt(t, filepath.Join(lib, "cruz.md"),
		"---\nid: cruz\ntitle: Cruz\ncategoria: simbolos\nresumo: Sinal.\n"+completeEditorialYAML+"---\n\nTexto.\n")
	rt := mustLoad(t, dir)

	entry, err := rt.GetLibraryEntry("cruz")
	if err != nil {
		t.Fatal(err)
	}
	assertPublishedComplete(t, entry.Editorial)
	if list := rt.ListLibrary(); len(list.Entries) != 1 || list.Entries[0].Summary != "Sinal." || list.Entries[0].Nature != entry.Editorial.Nature {
		t.Errorf("ListLibrary = %+v", list)
	}
}

func TestGlossaryTermsExposeEditorial(t *testing.T) {
	dir := basePackage(t)
	writeFileAt(t, filepath.Join(dir, "glossary", "batismo.md"),
		"---\nid: batismo\ntermo: Batismo\nnatureza: doutrinaria\nreferencias:\n  - tipo: catecismo\n    citacao: \"§1213\"\n---\n\nSacramento.\n")
	rt := mustLoad(t, dir)

	terms := rt.ListGlossary()
	if len(terms) != 1 {
		t.Fatalf("terms = %+v", terms)
	}
	ed := terms[0].Editorial
	if ed.Nature != NatureDoctrinal || len(ed.References) != 1 || ed.References[0].Citation != "§1213" || ed.Status != EditorialDraft {
		t.Errorf("editorial = %+v", ed)
	}
}

func TestGlossaryInvalidNatureFails(t *testing.T) {
	dir := basePackage(t)
	writeFileAt(t, filepath.Join(dir, "glossary", "x.md"), "---\nid: x\ntermo: X\nnatureza: devocional\n---\n\nTexto.\n")
	err := loadErr(t, dir)
	if !errors.Is(err, ErrInvalidGlossary) || !errors.Is(err, ErrInvalidEditorial) {
		t.Errorf("err = %v, want ErrInvalidGlossary and ErrInvalidEditorial", err)
	}
}

func TestTimelineEventExposesEditorial(t *testing.T) {
	dir := basePackage(t)
	writeFileAt(t, filepath.Join(dir, "timeline", "niceia.md"),
		"---\nid: niceia\ntitle: Niceia\nresumo: Concílio.\nano: 325\n"+completeEditorialYAML+"---\n\nExplicação.\n")
	rt := mustLoad(t, dir)

	event, err := rt.GetTimelineEvent("niceia")
	if err != nil {
		t.Fatal(err)
	}
	assertPublishedComplete(t, event.Editorial)
	if list := rt.ListTimeline(); len(list) != 1 || list[0].DateLabel != "325" {
		t.Errorf("ListTimeline = %+v", list)
	}
}

func TestQuizEditorial(t *testing.T) {
	t.Run("exposed without answers", func(t *testing.T) {
		rt := mustLoad(t, quizFixture(t, "natureza: historica\n"+twoQuestionQuiz))
		view, err := rt.GetQuiz("qa")
		if err != nil {
			t.Fatal(err)
		}
		if view.Editorial.Nature != NatureHistorical || view.Editorial.Status != EditorialDraft {
			t.Errorf("editorial = %+v", view.Editorial)
		}
	})
	t.Run("missing nature fails", func(t *testing.T) {
		dir := quizFixture(t, twoQuestionQuiz)
		writeFileAt(t, filepath.Join(dir, "quizzes", "qa.yaml"), twoQuestionQuiz)
		err := loadErr(t, dir)
		if !errors.Is(err, ErrInvalidQuiz) || !errors.Is(err, ErrInvalidEditorial) || !strings.Contains(err.Error(), "qa.yaml") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("unknown root key still fails", func(t *testing.T) {
		err := loadErr(t, quizFixture(t, "natureza: historica\nautor: X\n"+twoQuestionQuiz))
		if !errors.Is(err, ErrInvalidQuiz) || !strings.Contains(err.Error(), "autor") {
			t.Errorf("err = %v", err)
		}
	})
}
