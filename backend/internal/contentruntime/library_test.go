package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/db/dbtest"
)

const twoCategories = `- id: simbolos
  title: Símbolos
- id: liturgia
  title: Liturgia e objetos
`

func writeFileAt(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func libraryEntryFile(id, title, categoria, resumo, body string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\ncategoria: " + categoria + "\nnatureza: interpretativa" +
		"\nresumo: " + resumo + "\n---\n\n" + body + "\n"
}

func glossaryTermFile(id, termo, body string) string {
	return "---\nid: " + id + "\ntermo: " + termo + "\nnatureza: interpretativa\n---\n\n" + body + "\n"
}

// basePackage writes the minimum valid package (one lesson + catalog).
func basePackage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeLessonFile(t, dir, "l1", "Lição", "", "Corpo.")
	writeCatalogListing(t, dir, "l1")
	return dir
}

func libraryFixture(t *testing.T) string {
	t.Helper()
	dir := basePackage(t)
	lib := filepath.Join(dir, "library")
	writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories)
	writeFileAt(t, filepath.Join(lib, "simbolos", "pomba.md"), libraryEntryFile("pomba", "Pomba", "simbolos", "Ave da paz.", "# Pomba\n\nTexto."))
	writeFileAt(t, filepath.Join(lib, "cruz.md"), libraryEntryFile("cruz", "Cruz", "simbolos", "Sinal central.", "# Cruz\n\nTexto da cruz."))
	writeFileAt(t, filepath.Join(lib, "liturgia", "alva.md"), libraryEntryFile("alva", "Alva", "liturgia", "Veste branca.", "Texto da alva."))
	return dir
}

func TestFoldKeyOrdersIgnoringAccentsAndCase(t *testing.T) {
	terms := []struct{ text, id string }{{"Diácono", "d"}, {"Ágape", "a"}, {"batismo", "b"}}
	for i := 0; i < len(terms); i++ {
		for j := i + 1; j < len(terms); j++ {
			if lessFolded(terms[j].text, terms[j].id, terms[i].text, terms[i].id) {
				terms[i], terms[j] = terms[j], terms[i]
			}
		}
	}
	got := []string{terms[0].text, terms[1].text, terms[2].text}
	want := []string{"Ágape", "batismo", "Diácono"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
	if foldKey("ESPÍRITO Ação") != "espirito acao" {
		t.Errorf("foldKey = %q", foldKey("ESPÍRITO Ação"))
	}
}

func TestListLibraryExposesCategoriesAndOrderedSummaries(t *testing.T) {
	rt := mustLoad(t, libraryFixture(t))
	lib := rt.ListLibrary()

	if len(lib.Categories) != 2 || lib.Categories[0].ID != "simbolos" || lib.Categories[1].ID != "liturgia" {
		t.Fatalf("Categories = %+v", lib.Categories)
	}
	if lib.Categories[0].Title != "Símbolos" {
		t.Errorf("category title = %q", lib.Categories[0].Title)
	}

	var titles []string
	for _, e := range lib.Entries {
		titles = append(titles, e.Title)
	}
	if strings.Join(titles, ",") != "Cruz,Pomba,Alva" {
		t.Fatalf("entry order = %v, want Cruz,Pomba,Alva", titles)
	}
	if lib.Entries[0].Summary != "Sinal central." || lib.Entries[0].CategoryID != "simbolos" {
		t.Errorf("summary = %+v", lib.Entries[0])
	}

	for _, s := range lib.Entries {
		entry, err := rt.GetLibraryEntry(s.ID)
		if err != nil {
			t.Fatalf("GetLibraryEntry(%s): %v", s.ID, err)
		}
		if entry.BodyMarkdown == "" || entry.Title != s.Title || entry.CategoryID != s.CategoryID {
			t.Errorf("entry %s = %+v", s.ID, entry)
		}
	}
}

func TestDeclaredCategoryWithoutEntriesStaysValid(t *testing.T) {
	dir := libraryFixture(t)
	writeFileAt(t, filepath.Join(dir, "library", libraryCategoriesFile), twoCategories+"- id: devocoes\n  title: Devoções\n")
	rt := mustLoad(t, dir)

	lib := rt.ListLibrary()
	if len(lib.Categories) != 3 || lib.Categories[2].ID != "devocoes" || lib.Categories[2].Title != "Devoções" {
		t.Fatalf("Categories = %+v", lib.Categories)
	}
	for _, e := range lib.Entries {
		if e.CategoryID == "devocoes" {
			t.Fatalf("unexpected entry in empty category: %+v", e)
		}
	}
}

func TestGetLibraryEntryUnknownReturnsNotFound(t *testing.T) {
	rt := mustLoad(t, libraryFixture(t))
	_, err := rt.GetLibraryEntry("inexistente")
	if !errors.Is(err, ErrLibraryEntryNotFound) {
		t.Fatalf("err = %v, want ErrLibraryEntryNotFound", err)
	}
}

func TestLoadRejectsInconsistentLibrary(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, lib string)
	}{
		{"unknown category", func(t *testing.T, lib string) {
			writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories)
			writeFileAt(t, filepath.Join(lib, "rosario.md"), libraryEntryFile("rosario", "Rosário", "devocoes", "Oração.", "Texto."))
		}},
		{"file name differs from id", func(t *testing.T, lib string) {
			writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories)
			writeFileAt(t, filepath.Join(lib, "cruz-latina.md"), libraryEntryFile("cruz", "Cruz", "simbolos", "Sinal.", "Texto."))
		}},
		{"duplicate id across subdirectories", func(t *testing.T, lib string) {
			writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories)
			writeFileAt(t, filepath.Join(lib, "simbolos", "cruz.md"), libraryEntryFile("cruz", "Cruz", "simbolos", "Sinal.", "Texto."))
			writeFileAt(t, filepath.Join(lib, "liturgia", "cruz.md"), libraryEntryFile("cruz", "Cruz processional", "liturgia", "Objeto.", "Texto."))
		}},
		{"duplicate category", func(t *testing.T, lib string) {
			writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories+"- id: simbolos\n  title: De novo\n")
		}},
		{"empty summary", func(t *testing.T, lib string) {
			writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories)
			writeFileAt(t, filepath.Join(lib, "cruz.md"), libraryEntryFile("cruz", "Cruz", "simbolos", `""`, "Texto."))
		}},
		{"empty body", func(t *testing.T, lib string) {
			writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories)
			writeFileAt(t, filepath.Join(lib, "cruz.md"), libraryEntryFile("cruz", "Cruz", "simbolos", "Sinal.", ""))
		}},
		{"entries without categories file", func(t *testing.T, lib string) {
			writeFileAt(t, filepath.Join(lib, "cruz.md"), libraryEntryFile("cruz", "Cruz", "simbolos", "Sinal.", "Texto."))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := basePackage(t)
			tc.setup(t, filepath.Join(dir, "library"))
			rt, err := Load(dir, dbtest.Config(t))
			if err == nil {
				_ = rt.Close()
				t.Fatal("Load succeeded, want error")
			}
			if !errors.Is(err, ErrInvalidLibrary) {
				t.Fatalf("err = %v, want ErrInvalidLibrary", err)
			}
		})
	}
}

func TestPackageWithoutLibraryOrGlossaryLoadsEmpty(t *testing.T) {
	rt := mustLoad(t, basePackage(t))
	lib := rt.ListLibrary()
	if lib.Categories == nil || lib.Entries == nil || len(lib.Categories) != 0 || len(lib.Entries) != 0 {
		t.Fatalf("library = %+v, want empty non-nil", lib)
	}
	if g := rt.ListGlossary(); g == nil || len(g) != 0 {
		t.Fatalf("glossary = %+v, want empty non-nil", g)
	}
}

func TestListGlossaryReturnsTermsAlphabetically(t *testing.T) {
	dir := basePackage(t)
	g := filepath.Join(dir, "glossary")
	writeFileAt(t, filepath.Join(g, "diacono.md"), glossaryTermFile("diacono", "Diácono", "Ministro **ordenado**."))
	writeFileAt(t, filepath.Join(g, "agape.md"), glossaryTermFile("agape", "Ágape", "Amor fraterno."))
	writeFileAt(t, filepath.Join(g, "batismo.md"), glossaryTermFile("batismo", "batismo", "Primeiro sacramento."))
	rt := mustLoad(t, dir)

	terms := rt.ListGlossary()
	var got []string
	for _, term := range terms {
		got = append(got, term.Term)
	}
	if strings.Join(got, ",") != "Ágape,batismo,Diácono" {
		t.Fatalf("order = %v", got)
	}
	if terms[2].ID != "diacono" || terms[2].DefinitionMarkdown != "Ministro **ordenado**." {
		t.Errorf("term = %+v", terms[2])
	}
}

func TestLoadRejectsInconsistentGlossary(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
	}{
		{"file name differs from id", map[string]string{"diacono.md": glossaryTermFile("diacono-permanente", "Diácono", "Texto.")}},
		// Flat directory + file name = id makes a repeated id surface as a
		// file name mismatch; the loader's duplicate check is only a safeguard.
		{"repeated id caught by file name rule", map[string]string{
			"a.md": glossaryTermFile("a", "A", "Texto."),
			"b.md": "---\nid: a\ntermo: B\nnatureza: interpretativa\n---\n\nTexto.\n",
		}},
		{"empty term", map[string]string{"x.md": glossaryTermFile("x", `""`, "Texto.")}},
		{"empty definition", map[string]string{"x.md": glossaryTermFile("x", "X", "")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := basePackage(t)
			for name, content := range tc.files {
				writeFileAt(t, filepath.Join(dir, "glossary", name), content)
			}
			rt, err := Load(dir, dbtest.Config(t))
			if err == nil {
				_ = rt.Close()
				t.Fatal("Load succeeded, want error")
			}
			if !errors.Is(err, ErrInvalidGlossary) {
				t.Fatalf("err = %v, want ErrInvalidGlossary", err)
			}
		})
	}
}

func TestReadingLibraryAndGlossaryLeavesProgressUnchanged(t *testing.T) {
	dir := libraryFixture(t)
	writeFileAt(t, filepath.Join(dir, "glossary", "x.md"), glossaryTermFile("x", "X", "Texto."))
	rt := mustLoad(t, dir)
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "l1"); err != nil {
		t.Fatal(err)
	}
	before, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}

	_ = rt.ListLibrary()
	if _, err := rt.GetLibraryEntry("cruz"); err != nil {
		t.Fatal(err)
	}
	_ = rt.ListGlossary()

	after, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(before.CompletedLessonIDs, ",") != strings.Join(after.CompletedLessonIDs, ",") ||
		(before.LastActivity == nil) != (after.LastActivity == nil) {
		t.Fatalf("progress changed: before %+v after %+v", before, after)
	}
}

func TestDuplicateIDErrorNamesBothFiles(t *testing.T) {
	dir := basePackage(t)
	lib := filepath.Join(dir, "library")
	writeFileAt(t, filepath.Join(lib, libraryCategoriesFile), twoCategories)
	writeFileAt(t, filepath.Join(lib, "simbolos", "cruz.md"), libraryEntryFile("cruz", "Cruz", "simbolos", "Sinal.", "Texto."))
	writeFileAt(t, filepath.Join(lib, "liturgia", "cruz.md"), libraryEntryFile("cruz", "Cruz processional", "liturgia", "Objeto.", "Texto."))

	rt, err := Load(dir, dbtest.Config(t))
	if err == nil {
		_ = rt.Close()
		t.Fatal("Load succeeded, want error")
	}
	for _, want := range []string{filepath.Join("liturgia", "cruz.md"), filepath.Join("simbolos", "cruz.md")} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
}
