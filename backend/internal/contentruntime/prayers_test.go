package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func prayerFile(id, title, resumo, body string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nnatureza: interpretativa\nresumo: " + resumo + "\n---\n\n" + body + "\n"
}

func TestGetPrayerExposesOptionalFieldsOnlyWhenDeclared(t *testing.T) {
	rt := fixtureRuntime(t)
	full, err := rt.GetPrayer("oracao-de-exemplo")
	if err != nil {
		t.Fatal(err)
	}
	if full.Title != "Oração de Exemplo" || full.Summary == "" || full.Editorial.Nature != "interpretativa" {
		t.Errorf("prayer = %+v", full)
	}
	if full.BodyMarkdown != "Primeiro verso de exemplo,\nsegundo verso de exemplo." {
		t.Errorf("body = %q", full.BodyMarkdown)
	}
	if full.OriginMarkdown != "Origem **fictícia**, escrita para o teste." {
		t.Errorf("origin = %q", full.OriginMarkdown)
	}
	if full.Latin != "Oratio exempli,\nverbum probationis." {
		t.Errorf("latin = %q", full.Latin)
	}
	if full.Related == nil {
		t.Error("related is nil, want empty list")
	}

	plain, err := rt.GetPrayer("ave-de-teste")
	if err != nil {
		t.Fatal(err)
	}
	if plain.OriginMarkdown != "" || plain.Latin != "" {
		t.Errorf("plain prayer carries origin %q / latin %q", plain.OriginMarkdown, plain.Latin)
	}
}

func TestGetPrayerUnknownReturnsNotFound(t *testing.T) {
	if _, err := fixtureRuntime(t).GetPrayer("inexistente"); !errors.Is(err, ErrPrayerNotFound) {
		t.Fatalf("err = %v, want ErrPrayerNotFound", err)
	}
}

func TestListPrayersIsAlphabeticalIgnoringAccentsWithoutTexts(t *testing.T) {
	m := fixtureFS(t)
	delete(m, "prayers/oracao-de-exemplo.md")
	delete(m, "prayers/ave-de-teste.md")
	delete(m, "devotions/devocao-de-exemplo.md") // its steps name the deleted prayers
	delete(m, "devotions/devocao-simples.md")
	delete(m, "sins/pecado-de-exemplo.md") // its related items name them too
	for id, title := range map[string]string{"ave-maria": "Ave-Maria", "ato": "Ato de Contrição", "anjo": "Anjo da Guarda"} {
		m["prayers/"+id+".md"] = &fstest.MapFile{Data: []byte(prayerFile(id, title, "Resumo.", "Texto."))}
	}
	pkg, err := Build(m)
	if err != nil {
		t.Fatal(err)
	}
	rt := &Runtime{}
	rt.pkg.Store(pkg)
	var got []string
	for _, p := range rt.ListPrayers() {
		got = append(got, p.Title)
		if p.Summary != "Resumo." || p.Nature != "interpretativa" {
			t.Errorf("summary = %+v", p)
		}
	}
	if strings.Join(got, ",") != "Anjo da Guarda,Ato de Contrição,Ave-Maria" {
		t.Fatalf("order = %v", got)
	}
}

func TestPackageWithoutPrayersListsEmpty(t *testing.T) {
	rt := mustLoad(t, basePackage(t))
	if l := rt.ListPrayers(); l == nil || len(l) != 0 {
		t.Fatalf("prayers = %#v, want empty non-nil", l)
	}
}

func TestLoadRejectsInconsistentPrayers(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"empty id", map[string]string{"a.md": prayerFile(`""`, "A", "R.", "T.")}, "id is empty"},
		{"empty title", map[string]string{"a.md": prayerFile("a", `""`, "R.", "T.")}, "title is empty"},
		{"empty summary", map[string]string{"a.md": prayerFile("a", "A", `""`, "T.")}, "resumo is empty"},
		{"empty body", map[string]string{"a.md": prayerFile("a", "A", "R.", "")}, "body is empty"},
		{"file name differs from id", map[string]string{"credo.md": prayerFile("simbolo", "A", "R.", "T.")}, "differs from id"},
		{"missing natureza", map[string]string{"a.md": "---\nid: a\ntitle: A\nresumo: R.\n---\n\nT.\n"}, "natureza"},
		{"unknown natureza", map[string]string{"a.md": strings.Replace(prayerFile("a", "A", "R.", "T."), "interpretativa", "devocional", 1)}, "natureza"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := basePackage(t)
			for name, content := range tc.files {
				writeFileAt(t, filepath.Join(dir, "prayers", name), content)
			}
			_, err := Build(os.DirFS(dir))
			if !errors.Is(err, ErrInvalidPrayer) || !strings.Contains(err.Error(), "prayers/") || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want ErrInvalidPrayer naming the file and %q", err, tc.want)
			}
		})
	}
}

func TestLoadRejectsRepeatedPrayerID(t *testing.T) {
	// The file name must equal the id, so a repeated id is rejected by that rule.
	dir := basePackage(t)
	writeFileAt(t, filepath.Join(dir, "prayers", "a.md"), prayerFile("a", "A", "R.", "T."))
	writeFileAt(t, filepath.Join(dir, "prayers", "b.md"), prayerFile("a", "B", "R.", "T."))
	if _, err := Build(os.DirFS(dir)); !errors.Is(err, ErrInvalidPrayer) {
		t.Fatalf("err = %v, want ErrInvalidPrayer", err)
	}
}

func TestValidateDocumentPrayer(t *testing.T) {
	good := []byte(prayerFile("a", "A", "R.", "T."))
	if issues := ValidateDocument("prayers/a.md", good); len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	bad := []byte(prayerFile("a", "A", `""`, "T."))
	issues := ValidateDocument("prayers/a.md", bad)
	if len(issues) != 1 || issues[0].Path != "prayers/a.md" || issues[0].Code != CodeRequired || issues[0].Field != "resumo" {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestReloadKeepsPreviousPrayersWhenSummaryEmpty(t *testing.T) {
	m := reloadPackage("A", "")
	m["prayers/a.md"] = &fstest.MapFile{Data: []byte(prayerFile("a", "A", "R.", "T."))}
	src := &mapSource{fsys: m}
	rt := openMap(t, src)
	bad := reloadPackage("A", "")
	bad["prayers/a.md"] = &fstest.MapFile{Data: []byte(prayerFile("a", "A", `""`, "T."))}
	src.set(bad)
	if err := rt.Reload(t.Context()); err == nil {
		t.Fatal("Reload succeeded, want error")
	}
	if _, err := rt.GetPrayer("a"); err != nil {
		t.Fatalf("previous prayer lost: %v", err)
	}
}
