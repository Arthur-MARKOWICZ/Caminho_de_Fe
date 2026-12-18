package contentruntime

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
)

// withRelated prepends a relacionados list to the frontmatter of doc.
func withRelated(t *testing.T, m fstest.MapFS, doc string, items ...string) {
	t.Helper()
	raw := string(m[doc].Data)
	list := "relacionados:\n"
	for _, it := range items {
		list += "  - " + it + "\n"
	}
	m[doc] = &fstest.MapFile{Data: []byte(strings.Replace(raw, "---\n", "---\n"+list, 1))}
}

func TestBuildResolvesRelatedInFileOrder(t *testing.T) {
	m := fixtureFS(t)
	withRelated(t, m, "lessons/primeira-licao.md", "timeline:ideia-do-caminhos-da-fe", "glossary:trilha", "library:como-usar-a-biblioteca")
	withRelated(t, m, "timeline/ideia-do-caminhos-da-fe.md", "glossary:licao")
	p, err := Build(m)
	if err != nil {
		t.Fatal(err)
	}
	got := p.lessons["primeira-licao"].Related
	want := []Related{
		{"timeline", "ideia-do-caminhos-da-fe", p.timeline.byID["ideia-do-caminhos-da-fe"].Title, "/linha-do-tempo/ideia-do-caminhos-da-fe"},
		{"glossary", "trilha", p.glossary[len(p.glossary)-1].Term, "/glossario/trilha"},
		{"library", "como-usar-a-biblioteca", p.library.byID["como-usar-a-biblioteca"].Title, "/biblioteca/como-usar-a-biblioteca"},
	}
	if len(got) != 3 || got[0] != want[0] || got[2] != want[2] || got[1].Kind != "glossary" || got[1].Title == "" || got[1].Path != want[1].Path {
		t.Fatalf("related = %+v, want %+v", got, want)
	}
	if r := p.timeline.byID["ideia-do-caminhos-da-fe"].Related; len(r) != 1 || r[0].Title == "" {
		t.Fatalf("event related = %+v", r)
	}
	if r := p.library.byID["como-usar-a-biblioteca"].Related; r == nil || len(r) != 0 {
		t.Fatalf("entry related = %#v, want empty non-nil", r)
	}
}

func TestBuildResolvesRelatedPrayer(t *testing.T) {
	m := fixtureFS(t)
	withRelated(t, m, "lessons/primeira-licao.md", "prayer:oracao-de-exemplo")
	withRelated(t, m, "prayers/ave-de-teste.md", "prayer:oracao-de-exemplo", "glossary:trilha")
	p, err := Build(m)
	if err != nil {
		t.Fatal(err)
	}
	want := Related{"prayer", "oracao-de-exemplo", "Oração de Exemplo", "/oracoes/oracao-de-exemplo"}
	if got := p.lessons["primeira-licao"].Related; len(got) != 1 || got[0] != want {
		t.Fatalf("lesson related = %+v, want %+v", got, want)
	}
	if got := p.prayers.byID["ave-de-teste"].Related; len(got) != 2 || got[0] != want || got[1].Path != "/glossario/trilha" {
		t.Fatalf("prayer related = %+v", got)
	}
	if got := p.prayers.byID["oracao-de-exemplo"].Related; got == nil || len(got) != 0 {
		t.Fatalf("target related = %#v, want empty non-nil (relation is not mirrored)", got)
	}
}

func TestValidateRelatedPrayerMissing(t *testing.T) {
	for _, doc := range []string{"lessons/primeira-licao.md", "library/como-usar-a-biblioteca.md", "timeline/ideia-do-caminhos-da-fe.md", "prayers/ave-de-teste.md"} {
		m := fixtureFS(t)
		withRelated(t, m, doc, "prayer:inexistente")
		issues := ValidatePackage(m)
		if len(issues) != 1 {
			t.Fatalf("%s: issues = %+v", doc, issues)
		}
		if i := findIssue(t, issues, CodeBrokenReference, "relacionados"); i.Path != doc {
			t.Errorf("path = %q, want %q", i.Path, doc)
		}
	}
}

func TestValidateRelatedErrors(t *testing.T) {
	cases := []struct {
		name, code string
		items      []string
	}{
		{"missing target", CodeBrokenReference, []string{"glossary:inexistente"}},
		{"lesson as target", CodeInvalidRelated, []string{"lesson:primeira-licao"}},
		{"bad form", CodeInvalidRelated, []string{"glossario"}},
		{"repeated", CodeInvalidRelated, []string{"glossary:trilha", "glossary:trilha"}},
	}
	for _, c := range cases {
		for _, doc := range []string{"lessons/primeira-licao.md", "library/como-usar-a-biblioteca.md", "timeline/ideia-do-caminhos-da-fe.md"} {
			m := fixtureFS(t)
			withRelated(t, m, doc, c.items...)
			issues := ValidatePackage(m)
			if len(issues) != 1 {
				t.Fatalf("%s %s: issues = %+v", c.name, doc, issues)
			}
			i := findIssue(t, issues, c.code, "relacionados")
			if i.Path != doc {
				t.Errorf("%s: path = %q, want %q", c.name, i.Path, doc)
			}
		}
	}
}

func TestValidateDocumentChecksRelatedFormatOnly(t *testing.T) {
	m := fixtureFS(t)
	withRelated(t, m, "lessons/primeira-licao.md", "glossary:inexistente")
	if issues := ValidateDocument("lessons/primeira-licao.md", m["lessons/primeira-licao.md"].Data); len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	withRelated(t, m, "lessons/primeira-licao.md", "lesson:x")
	findIssue(t, ValidateDocument("lessons/primeira-licao.md", m["lessons/primeira-licao.md"].Data), CodeInvalidRelated, "relacionados")
}

func TestReloadKeepsPreviousContentWhenRelatedMissing(t *testing.T) {
	src := &mapSource{fsys: reloadPackage("A", "")}
	rt := openMap(t, src)
	src.set(reloadPackage("B", "relacionados:\n  - glossary:nada\n"))
	if err := rt.Reload(context.Background()); err == nil {
		t.Fatal("Reload succeeded, want error")
	}
	if got := lessonTitle(t, rt); got != "A" {
		t.Fatalf("title = %q, want A", got)
	}
}

func TestBuildResolvesRelatedSaint(t *testing.T) {
	m := fixtureFS(t)
	withRelated(t, m, "lessons/primeira-licao.md", "saint:santa-de-exemplo")
	withRelated(t, m, "saints/santa-de-exemplo.md", "prayer:oracao-de-exemplo", "timeline:ideia-do-caminhos-da-fe")
	p, err := Build(m)
	if err != nil {
		t.Fatal(err)
	}
	want := Related{"saint", "santa-de-exemplo", "Santa de Exemplo", "/santos/santa-de-exemplo"}
	if got := p.lessons["primeira-licao"].Related; len(got) != 1 || got[0] != want {
		t.Fatalf("lesson related = %+v, want %+v", got, want)
	}
	got := p.saints.byID["santa-de-exemplo"].Related
	if len(got) != 2 || got[0].Path != "/oracoes/oracao-de-exemplo" || got[1].Kind != "timeline" {
		t.Fatalf("saint related = %+v", got)
	}
}

func TestValidateRelatedSaintMissing(t *testing.T) {
	for _, doc := range []string{"lessons/primeira-licao.md", "saints/santa-de-exemplo.md"} {
		m := fixtureFS(t)
		withRelated(t, m, doc, "saint:inexistente")
		issues := ValidatePackage(m)
		if len(issues) != 1 {
			t.Fatalf("%s: issues = %+v", doc, issues)
		}
		if i := findIssue(t, issues, CodeBrokenReference, "relacionados"); i.Path != doc {
			t.Errorf("path = %q, want %q", i.Path, doc)
		}
	}
}
