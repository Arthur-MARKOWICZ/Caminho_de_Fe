package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// devotionFile builds a devotion with the given extra front matter lines.
func devotionFile(id, title, resumo, extra, body string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nresumo: " + resumo + "\nnatureza: interpretativa\n" + extra + "---\n\n" + body + "\n"
}

func devotionPackage(t *testing.T, file, content string) error {
	t.Helper()
	dir := basePackage(t)
	writeFileAt(t, filepath.Join(dir, "prayers", "p.md"), prayerFile("p", "P", "R.", "Texto."))
	writeFileAt(t, filepath.Join(dir, "devotions", file), content)
	_, err := Build(os.DirFS(dir))
	return err
}

func TestGetDevotionResolvesPrayersAndKeepsGroupsInOrder(t *testing.T) {
	d, err := fixtureRuntime(t).GetDevotion("devocao-de-exemplo")
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "Devoção de Exemplo" || d.Editorial.Nature != "interpretativa" || !strings.Contains(d.BodyMarkdown, "fictícia") {
		t.Errorf("devotion = %+v", d.DevotionSummary)
	}
	if len(d.Opening) != 2 || d.Opening[0].Prayer == nil || d.Opening[0].Prayer.Title != "Oração de Exemplo" || d.Opening[0].Times != 1 ||
		!strings.Contains(d.Opening[0].Prayer.BodyMarkdown, "Primeiro verso") {
		t.Errorf("opening = %+v", d.Opening)
	}
	if s := d.Opening[1]; s.Prayer != nil || s.Instruction != "Faça uma pausa de silêncio." {
		t.Errorf("instruction step = %+v", s)
	}
	if len(d.Decade) != 2 || d.Decade[1].Prayer.ID != "ave-de-teste" || d.Decade[1].Times != 3 {
		t.Errorf("decade = %+v", d.Decade)
	}
	if len(d.Groups) != 2 || d.Groups[0].ID != "alfa" || d.Groups[1].ID != "beta" {
		t.Fatalf("groups = %+v", d.Groups)
	}
	g := d.Groups[0]
	if len(g.Weekdays) != 2 || g.Weekdays[0] != 1 || g.Weekdays[1] != 6 || len(g.Mysteries) != 2 ||
		g.Mysteries[0].Title != "Primeiro Mistério" || g.Mysteries[1].Reference != "Lc 1,39-56" {
		t.Errorf("group = %+v", g)
	}
}

func TestDevotionWithoutGroupsIsValidAndExposesEmptyGroups(t *testing.T) {
	d, err := fixtureRuntime(t).GetDevotion("devocao-simples")
	if err != nil {
		t.Fatal(err)
	}
	if d.Groups == nil || len(d.Groups) != 0 || d.Decade == nil || len(d.Closing) != 0 {
		t.Errorf("devotion = %+v", d)
	}
}

func TestGetDevotionUnknownReturnsNotFound(t *testing.T) {
	if _, err := fixtureRuntime(t).GetDevotion("inexistente"); !errors.Is(err, ErrDevotionNotFound) {
		t.Fatalf("err = %v, want ErrDevotionNotFound", err)
	}
}

func TestListDevotionsIsAlphabeticalIgnoringAccents(t *testing.T) {
	var got []string
	for _, d := range fixtureRuntime(t).ListDevotions() {
		got = append(got, d.Title)
	}
	if strings.Join(got, ",") != "Ábaco de Orações,Devoção de Exemplo" {
		t.Fatalf("order = %v", got)
	}
}

func TestPackageWithoutDevotionsListsEmpty(t *testing.T) {
	rt := mustLoad(t, basePackage(t))
	if l := rt.ListDevotions(); l == nil || len(l) != 0 {
		t.Fatalf("devotions = %#v, want empty non-nil", l)
	}
}

func TestLoadRejectsInconsistentDevotions(t *testing.T) {
	step := "abertura:\n  - oracao: p\n"
	grp := func(dias, mist string) string {
		return "dezena:\n  - oracao: p\ngrupos:\n  - id: g\n    nome: G\n    dias: " + dias + "\n    misterios:\n" + mist
	}
	okMyst := "      - titulo: T\n        referencia: Lc 1\n"
	cases := []struct {
		name, file, content, want string
	}{
		{"empty id", "a.md", devotionFile(`""`, "A", "R.", step, "C."), "id is empty"},
		{"empty title", "a.md", devotionFile("a", `""`, "R.", step, "C."), "title is empty"},
		{"empty summary", "a.md", devotionFile("a", "A", `""`, step, "C."), "resumo is empty"},
		{"empty body", "a.md", devotionFile("a", "A", "R.", step, ""), "body is empty"},
		{"file name differs from id", "b.md", devotionFile("a", "A", "R.", step, "C."), "differs from id"},
		{"step with neither", "a.md", devotionFile("a", "A", "R.", "abertura:\n  - vezes: 2\n", "C."), "abertura[0]"},
		{"step with both", "a.md", devotionFile("a", "A", "R.", "abertura:\n  - oracao: p\n    instrucao: X\n", "C."), "abertura[0]"},
		{"unknown prayer", "a.md", devotionFile("a", "A", "R.", "abertura:\n  - oracao: inexistente\n", "C."), `abertura[0]: prayer "inexistente"`},
		{"weekday in two groups", "a.md", devotionFile("a", "A", "R.", grp("[0]", okMyst)+"  - id: h\n    nome: H\n    dias: [0]\n    misterios:\n"+okMyst, "C."), "weekday 0"},
		{"weekday out of range", "a.md", devotionFile("a", "A", "R.", grp("[7]", okMyst), "C."), "dias"},
		{"mystery without reference", "a.md", devotionFile("a", "A", "R.", grp("[0]", "      - titulo: T\n"), "C."), "misterios[0]"},
		{"groups without decade", "a.md", devotionFile("a", "A", "R.", "grupos:\n  - id: g\n    nome: G\n", "C."), "dezena is empty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := devotionPackage(t, tc.file, tc.content)
			if !errors.Is(err, ErrInvalidDevotion) || !strings.Contains(err.Error(), "devotions/"+tc.file) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want ErrInvalidDevotion naming the file and %q", err, tc.want)
			}
		})
	}
}

func TestDevotionStepTimesDefaultsToOne(t *testing.T) {
	m := fixtureFS(t)
	m["devotions/a.md"] = &fstest.MapFile{Data: []byte(devotionFile("a", "A", "R.", "abertura:\n  - oracao: ave-de-teste\n", "C."))}
	pkg, err := Build(m)
	if err != nil {
		t.Fatal(err)
	}
	if got := pkg.devotions.byID["a"].Opening[0].Times; got != 1 {
		t.Fatalf("times = %d, want 1", got)
	}
}

func TestValidateDocumentDevotion(t *testing.T) {
	good := []byte(devotionFile("a", "A", "R.", "abertura:\n  - oracao: p\n", "C."))
	if issues := ValidateDocument("devotions/a.md", good); len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	bad := []byte(devotionFile("a", "A", `""`, "", "C."))
	issues := ValidateDocument("devotions/a.md", bad)
	if len(issues) != 1 || issues[0].Path != "devotions/a.md" || issues[0].Code != CodeRequired || issues[0].Field != "resumo" {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestValidatePackageReportsUnknownPrayerAsBrokenReference(t *testing.T) {
	m := fixtureFS(t)
	m["devotions/a.md"] = &fstest.MapFile{Data: []byte(devotionFile("a", "A", "R.", "abertura:\n  - oracao: inexistente\n", "C."))}
	issues := ValidatePackage(m)
	if len(issues) != 1 || issues[0].Path != "devotions/a.md" || issues[0].Code != CodeBrokenReference || issues[0].Field != "abertura" ||
		!strings.Contains(issues[0].Message, "abertura[0]") || !strings.Contains(issues[0].Message, `"inexistente"`) {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestReloadKeepsPreviousDevotionsWhenSummaryEmpty(t *testing.T) {
	m := reloadPackage("A", "")
	m["devotions/a.md"] = &fstest.MapFile{Data: []byte(devotionFile("a", "A", "R.", "", "C."))}
	src := &mapSource{fsys: m}
	rt := openMap(t, src)
	bad := reloadPackage("A", "")
	bad["devotions/a.md"] = &fstest.MapFile{Data: []byte(devotionFile("a", "A", `""`, "", "C."))}
	src.set(bad)
	if err := rt.Reload(t.Context()); err == nil {
		t.Fatal("Reload succeeded, want error")
	}
	if _, err := rt.GetDevotion("a"); err != nil {
		t.Fatalf("previous devotion lost: %v", err)
	}
}
