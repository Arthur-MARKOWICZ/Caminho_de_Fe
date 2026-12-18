package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func saintFile(id, title, resumo, known, body string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nnatureza: historica\nresumo: " + resumo + "\nconhecidoPor: " + known + "\n---\n\n" + body + "\n"
}

func TestGetSaintExposesOptionalFieldsOnlyWhenDeclared(t *testing.T) {
	rt := fixtureRuntime(t)
	full, err := rt.GetSaint("santa-de-exemplo")
	if err != nil {
		t.Fatal(err)
	}
	if full.Title != "Santa de Exemplo" || full.KnownFor != "Ser personagem de teste." || full.Epoch != "séc. fictício" || full.Editorial.Nature != "historica" {
		t.Errorf("saint = %+v", full)
	}
	if full.BodyMarkdown != "Vida fictícia, escrita para o teste." || strings.Contains(full.BodyMarkdown, "lenda") {
		t.Errorf("body = %q", full.BodyMarkdown)
	}
	if full.Tradition != "Conta-se, **sem prova**, uma lenda fictícia." {
		t.Errorf("tradition = %q", full.Tradition)
	}
	if strings.Join(full.Patronage, ",") != "Testes,Fixtures" {
		t.Errorf("patronage = %v", full.Patronage)
	}
	if len(full.Works) != 2 || full.Works[0].Title != "Livro Fictício" || full.Works[0].About != "Obra inventada para o teste." || full.Works[1].Title != "Carta Fictícia" {
		t.Errorf("works = %+v", full.Works)
	}
	if full.Prayer == nil || full.Prayer.Name != "Oração Fictícia" || full.Prayer.About == "" {
		t.Errorf("prayer = %+v", full.Prayer)
	}
	if full.Related == nil {
		t.Error("related is nil, want empty list")
	}

	plain, err := rt.GetSaint("santo-simples")
	if err != nil {
		t.Fatal(err)
	}
	if plain.Epoch != "" || plain.Tradition != "" || plain.Prayer != nil || plain.Patronage == nil || len(plain.Patronage) != 0 || plain.Works == nil || len(plain.Works) != 0 {
		t.Errorf("plain saint = %+v", plain)
	}
}

func TestGetSaintUnknownReturnsNotFound(t *testing.T) {
	if _, err := fixtureRuntime(t).GetSaint("inexistente"); !errors.Is(err, ErrSaintNotFound) {
		t.Fatalf("err = %v, want ErrSaintNotFound", err)
	}
}

func TestListSaintsIsAlphabeticalIgnoringAccentsWithoutBodies(t *testing.T) {
	m := fixtureFS(t)
	delete(m, "saints/santa-de-exemplo.md")
	delete(m, "saints/santo-simples.md")
	for id, title := range map[string]string{"antonio": "Santo Antônio", "clara": "Santa Clara", "agostinho": "Santo Agostinho"} {
		m["saints/"+id+".md"] = &fstest.MapFile{Data: []byte(saintFile(id, title, "Resumo.", "Algo.", "Vida."))}
	}
	pkg, err := Build(m)
	if err != nil {
		t.Fatal(err)
	}
	rt := &Runtime{}
	rt.pkg.Store(pkg)
	var got []string
	for _, s := range rt.ListSaints() {
		got = append(got, s.Title)
		if s.Summary != "Resumo." || s.Nature != "historica" {
			t.Errorf("summary = %+v", s)
		}
	}
	if strings.Join(got, ",") != "Santa Clara,Santo Agostinho,Santo Antônio" {
		t.Fatalf("order = %v", got)
	}
}

func TestPackageWithoutSaintsListsEmpty(t *testing.T) {
	rt := mustLoad(t, basePackage(t))
	if l := rt.ListSaints(); l == nil || len(l) != 0 {
		t.Fatalf("saints = %#v, want empty non-nil", l)
	}
}

func TestLoadRejectsInconsistentSaints(t *testing.T) {
	ok := saintFile("a", "A", "R.", "K.", "V.")
	cases := []struct {
		name, file, content, want string
	}{
		{"empty id", "a.md", saintFile(`""`, "A", "R.", "K.", "V."), "id is empty"},
		{"empty title", "a.md", saintFile("a", `""`, "R.", "K.", "V."), "title is empty"},
		{"empty summary", "a.md", saintFile("a", "A", `""`, "K.", "V."), "resumo is empty"},
		{"empty known-for", "a.md", saintFile("a", "A", "R.", `""`, "V."), "conhecidoPor is empty"},
		{"empty body", "a.md", saintFile("a", "A", "R.", "K.", ""), "body is empty"},
		{"file name differs from id", "bento.md", saintFile("sao-bento", "A", "R.", "K.", "V."), "differs from id"},
		{"missing natureza", "a.md", "---\nid: a\ntitle: A\nresumo: R.\nconhecidoPor: K.\n---\n\nV.\n", "natureza"},
		{"work without sobre", "a.md", strings.Replace(ok, "---\n\nV.", "obras:\n  - titulo: Obra\n    sobre: \"\"\n---\n\nV.", 1), "obras[0]"},
		{"work without titulo", "a.md", strings.Replace(ok, "---\n\nV.", "obras:\n  - sobre: Algo\n---\n\nV.", 1), "obras[0]"},
		{"prayer without sobre", "a.md", strings.Replace(ok, "---\n\nV.", "oracao:\n  nome: Paz\n---\n\nV.", 1), "oracao"},
		{"prayer without nome", "a.md", strings.Replace(ok, "---\n\nV.", "oracao:\n  sobre: Algo\n---\n\nV.", 1), "oracao"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := basePackage(t)
			writeFileAt(t, filepath.Join(dir, "saints", tc.file), tc.content)
			_, err := Build(os.DirFS(dir))
			if !errors.Is(err, ErrInvalidSaint) || !strings.Contains(err.Error(), "saints/") || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want ErrInvalidSaint naming the file and %q", err, tc.want)
			}
		})
	}
}

func TestLoadRejectsRepeatedSaintID(t *testing.T) {
	// The file name must equal the id, so a repeated id is rejected by that rule.
	dir := basePackage(t)
	writeFileAt(t, filepath.Join(dir, "saints", "a.md"), saintFile("a", "A", "R.", "K.", "V."))
	writeFileAt(t, filepath.Join(dir, "saints", "b.md"), saintFile("a", "B", "R.", "K.", "V."))
	if _, err := Build(os.DirFS(dir)); !errors.Is(err, ErrInvalidSaint) {
		t.Fatalf("err = %v, want ErrInvalidSaint", err)
	}
}

func TestValidateDocumentSaint(t *testing.T) {
	good := []byte(saintFile("a", "A", "R.", "K.", "V."))
	if issues := ValidateDocument("saints/a.md", good); len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	bad := []byte(saintFile("a", "A", `""`, "K.", "V."))
	issues := ValidateDocument("saints/a.md", bad)
	if len(issues) != 1 || issues[0].Path != "saints/a.md" || issues[0].Code != CodeRequired || issues[0].Field != "resumo" {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestReloadKeepsPreviousSaintsWhenSummaryEmpty(t *testing.T) {
	m := reloadPackage("A", "")
	m["saints/a.md"] = &fstest.MapFile{Data: []byte(saintFile("a", "A", "R.", "K.", "V."))}
	src := &mapSource{fsys: m}
	rt := openMap(t, src)
	bad := reloadPackage("A", "")
	bad["saints/a.md"] = &fstest.MapFile{Data: []byte(saintFile("a", "A", `""`, "K.", "V."))}
	src.set(bad)
	if err := rt.Reload(t.Context()); err == nil {
		t.Fatal("Reload succeeded, want error")
	}
	if _, err := rt.GetSaint("a"); err != nil {
		t.Fatalf("previous saint lost: %v", err)
	}
}
