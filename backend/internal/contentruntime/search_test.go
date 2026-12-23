package contentruntime

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func fixtureRuntime(t *testing.T) *Runtime {
	t.Helper()
	pkg, err := Build(os.DirFS(fixtureContentDir(t)))
	if err != nil {
		t.Fatal(err)
	}
	r := &Runtime{}
	r.pkg.Store(pkg)
	return r
}

func TestBuildIndexesEveryKind(t *testing.T) {
	pkg, err := Build(os.DirFS(fixtureContentDir(t)))
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, d := range pkg.index {
		count[d.kind]++
	}
	want := map[string]int{
		KindLesson: len(pkg.lessons), KindLibrary: len(pkg.library.entries),
		KindGlossary: len(pkg.glossary), KindTimeline: len(pkg.timeline.events),
		KindPrayer: len(pkg.prayers.list), KindSin: len(pkg.sins.list),
	}
	for k, n := range want {
		if n == 0 || count[k] != n {
			t.Errorf("%s docs = %d, want %d", k, count[k], n)
		}
	}
}

func TestSearchFoldsAccentsAndMatchesPartial(t *testing.T) {
	r := fixtureRuntime(t)
	for _, q := range []string{"licao", "LIÇÃO", " lic "} {
		got, err := r.Search(q)
		if err != nil || got.Total == 0 {
			t.Fatalf("Search(%q) = %+v, %v", q, got, err)
		}
	}
}

func TestSearchTooShort(t *testing.T) {
	r := fixtureRuntime(t)
	for _, q := range []string{"", "a", "  a  ", " "} {
		if _, err := r.Search(q); err != ErrQueryTooShort {
			t.Errorf("Search(%q) err = %v", q, err)
		}
	}
}

func searchSource() fstest.MapFS {
	fs := reloadPackage("Espírito Santo", "")
	fs["lessons/alpha.md"] = &fstest.MapFile{Data: []byte("---\nid: alpha\ntitle: Alfa\nnatureza: interpretativa\n---\n\nTexto sobre o **Espírito** Santo e a graça.\n")}
	fs["library/b.md"] = &fstest.MapFile{Data: []byte("---\nid: b\ntitle: Espírito do Corpo\nresumo: resumo\ncategoria: c\nnatureza: interpretativa\n---\n\nCorpo.\n")}
	fs["library/categorias.yaml"] = &fstest.MapFile{Data: []byte("- id: c\n  title: C\n")}
	return fs
}

func TestSearchOrderSnippetAndLimit(t *testing.T) {
	src := searchSource()
	pkg, err := Build(src)
	if err != nil {
		t.Fatal(err)
	}
	r := &Runtime{}
	r.pkg.Store(pkg)
	got, err := r.Search("espirito")
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 || got.Results[0].ID != "b" || got.Results[1].ID != "alpha" {
		t.Fatalf("results = %+v", got)
	}
	if s := got.Results[1].Snippet; !strings.Contains(s, "Espírito Santo") || strings.Contains(s, "*") {
		t.Errorf("lesson snippet = %q", s)
	}
	if got.Results[1].Path != "/trilhas/t1/cursos/c1/modulos/m1/licoes/alpha" {
		t.Errorf("path = %q", got.Results[1].Path)
	}
	if s := got.Results[0].Snippet; s != "resumo" {
		t.Errorf("title-only snippet = %q, want summary", s)
	}

	many := fstest.MapFS{"library/categorias.yaml": src["library/categorias.yaml"], "catalog.yaml": src["catalog.yaml"], "lessons/alpha.md": src["lessons/alpha.md"]}
	for i := range 60 {
		many[fmt.Sprintf("library/e%02d.md", i)] = &fstest.MapFile{Data: []byte(fmt.Sprintf("---\nid: e%02d\ntitle: Item %02d\nresumo: s\ncategoria: c\nnatureza: interpretativa\n---\n\nTexto comum.\n", i, i))}
	}
	pkg, err = Build(many)
	if err != nil {
		t.Fatal(err)
	}
	r.pkg.Store(pkg)
	got, _ = r.Search("item")
	if got.Total != 60 || len(got.Results) != 50 {
		t.Errorf("total = %d, len = %d", got.Total, len(got.Results))
	}
}

func TestSearchFollowsReload(t *testing.T) {
	src := &mapSource{fsys: reloadPackage("Velho", "")}
	rt := openMap(t, src)
	if got, _ := rt.Search("velho"); got.Total != 1 {
		t.Fatalf("before reload total = %d", got.Total)
	}
	src.set(reloadPackage("Novo", ""))
	if err := rt.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, _ := rt.Search("novo"); got.Total != 1 {
		t.Errorf("new title total = %d", got.Total)
	}
	if got, _ := rt.Search("velho"); got.Total != 0 {
		t.Errorf("old title total = %d", got.Total)
	}
}

func TestSearchFindsPrayerByTitleAndBody(t *testing.T) {
	r := fixtureRuntime(t)
	for _, q := range []string{"oracao de exemplo", "segundo verso"} {
		got, err := r.Search(q)
		if err != nil || got.Total != 1 {
			t.Fatalf("Search(%q) = %+v, %v", q, got, err)
		}
		if h := got.Results[0]; h.Kind != KindPrayer || h.ID != "oracao-de-exemplo" || h.Path != "/oracoes/oracao-de-exemplo" {
			t.Errorf("hit = %+v", h)
		}
	}
}

func TestSearchPrayerComesAfterOtherKindsOnTie(t *testing.T) {
	src := searchSource()
	src["prayers/espirito.md"] = &fstest.MapFile{Data: []byte("---\nid: espirito\ntitle: Espírito\nresumo: r\nnatureza: interpretativa\n---\n\nTexto.\n")}
	pkg, err := Build(src)
	if err != nil {
		t.Fatal(err)
	}
	r := &Runtime{}
	r.pkg.Store(pkg)
	got, err := r.Search("espirito")
	if err != nil {
		t.Fatal(err)
	}
	// title matches: library "b" and prayer "espirito"; lesson "alpha" matches only in the body.
	if got.Total != 3 || got.Results[0].Kind != KindLibrary || got.Results[1].Kind != KindPrayer || got.Results[2].Kind != KindLesson {
		t.Fatalf("results = %+v", got.Results)
	}
}

func TestSearchFindsSaintByNameAndBody(t *testing.T) {
	r := fixtureRuntime(t)
	for _, q := range []string{"santa de exemplo", "vida ficticia"} {
		got, err := r.Search(q)
		if err != nil || got.Total != 1 {
			t.Fatalf("Search(%q) = %+v, %v", q, got, err)
		}
		if h := got.Results[0]; h.Kind != KindSaint || h.ID != "santa-de-exemplo" || h.Path != "/santos/santa-de-exemplo" {
			t.Errorf("hit = %+v", h)
		}
	}
}

func TestSearchSaintComesAfterPrayerOnTie(t *testing.T) {
	src := searchSource()
	src["prayers/espirito.md"] = &fstest.MapFile{Data: []byte("---\nid: espirito\ntitle: Espírito\nresumo: r\nnatureza: interpretativa\n---\n\nTexto.\n")}
	src["saints/espirito-santo.md"] = &fstest.MapFile{Data: []byte(saintFile("espirito-santo", "Espírito Santo", "r", "k", "Texto."))}
	pkg, err := Build(src)
	if err != nil {
		t.Fatal(err)
	}
	r := &Runtime{}
	r.pkg.Store(pkg)
	got, err := r.Search("espirito")
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 4 || got.Results[0].Kind != KindLibrary || got.Results[1].Kind != KindPrayer || got.Results[2].Kind != KindSaint || got.Results[3].Kind != KindLesson {
		t.Fatalf("results = %+v", got.Results)
	}
}

func TestSearchFindsSinByName(t *testing.T) {
	got, err := fixtureRuntime(t).Search("vicio de exemplo")
	if err != nil || got.Total != 1 {
		t.Fatalf("results = %+v, %v", got, err)
	}
	if h := got.Results[0]; h.Kind != KindSin || h.ID != "pecado-de-exemplo" || h.Path != "/pecados-capitais/pecado-de-exemplo" {
		t.Errorf("hit = %+v", h)
	}
}

func TestSearchSinComesAfterSaintOnTie(t *testing.T) {
	src := searchSource()
	src["saints/espirito-santo.md"] = &fstest.MapFile{Data: []byte(saintFile("espirito-santo", "Espírito Santo", "r", "k", "Texto."))}
	src["sins/a.md"] = &fstest.MapFile{Data: []byte(sinFile("a", "Espírito", "1"))}
	pkg, err := Build(src)
	if err != nil {
		t.Fatal(err)
	}
	r := &Runtime{}
	r.pkg.Store(pkg)
	got, err := r.Search("espirito")
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, h := range got.Results {
		if h.Kind == KindSaint || h.Kind == KindSin {
			kinds = append(kinds, h.Kind)
		}
	}
	if strings.Join(kinds, ",") != KindSaint+","+KindSin {
		t.Fatalf("results = %+v", got.Results)
	}
}
