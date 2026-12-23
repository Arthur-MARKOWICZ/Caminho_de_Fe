package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// virtueFile builds a valid virtue; tests break it with strings.Replace.
func virtueFile(id, title, ordem string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nresumo: R.\ngrupo: cardeal\nordem: " + ordem + "\n" +
		"praticas:\n  - area: Família\n    exemplo: Primeiro exemplo.\n  - area: Internet\n    exemplo: Segundo exemplo.\n" +
		"opostos:\n  falta: Falta.\n  excesso: Excesso.\n" +
		"proposito: Propósito.\nexame:\n  - Um?\n  - Dois?\n  - Três?\n" +
		"natureza: interpretativa\n---\n\nEnsino.\n"
}

func virtuePackage(t *testing.T, file, content string) string {
	t.Helper()
	dir := basePackage(t)
	writeFileAt(t, filepath.Join(dir, "virtues", file), content)
	return dir
}

func TestGetVirtueExposesPracticalFieldsInFileOrderApartFromBody(t *testing.T) {
	// The catalog does not list the virtue: it needs no place in a trail.
	rt := mustLoad(t, virtuePackage(t, "a.md", virtueFile("a", "A", "1")))
	v, err := rt.GetVirtue("a")
	if err != nil {
		t.Fatal(err)
	}
	if v.ID != "a" || v.Title != "A" || v.Summary != "R." || v.Group != "cardeal" || v.BodyMarkdown != "Ensino." ||
		v.Purpose != "Propósito." || v.Editorial.Nature != "interpretativa" {
		t.Errorf("virtue = %+v", v)
	}
	want := []VirtuePractice{{Area: "Família", Example: "Primeiro exemplo."}, {Area: "Internet", Example: "Segundo exemplo."}}
	if !reflect.DeepEqual(v.Practices, want) {
		t.Errorf("practices = %+v", v.Practices)
	}
	if !slices.Equal(v.Examination, []string{"Um?", "Dois?", "Três?"}) {
		t.Errorf("examination = %v", v.Examination)
	}
	if v.Opposites == nil || v.Opposites.Lack != "Falta." || v.Opposites.Excess != "Excesso." {
		t.Errorf("opposites = %+v", v.Opposites)
	}
}

func TestGetVirtueWithoutExcessOrOpposites(t *testing.T) {
	onlyLack := strings.Replace(virtueFile("a", "A", "1"), "  excesso: Excesso.\n", "", 1)
	v, err := mustLoad(t, virtuePackage(t, "a.md", onlyLack)).GetVirtue("a")
	if err != nil {
		t.Fatal(err)
	}
	if v.Opposites == nil || v.Opposites.Lack != "Falta." || v.Opposites.Excess != "" {
		t.Errorf("opposites = %+v", v.Opposites)
	}

	none := strings.Replace(virtueFile("a", "A", "1"), "opostos:\n  falta: Falta.\n  excesso: Excesso.\n", "", 1)
	if v, err = mustLoad(t, virtuePackage(t, "a.md", none)).GetVirtue("a"); err != nil || v.Opposites != nil {
		t.Errorf("opposites = %+v, err = %v", v.Opposites, err)
	}
}

func TestGetVirtueUnknownReturnsNotFound(t *testing.T) {
	if _, err := mustLoad(t, basePackage(t)).GetVirtue("inexistente"); !errors.Is(err, ErrVirtueNotFound) {
		t.Fatalf("err = %v, want ErrVirtueNotFound", err)
	}
}

func TestListVirtuesIsOrderedByOrdemThenTitle(t *testing.T) {
	dir := basePackage(t)
	for _, v := range [][3]string{{"a", "Zelo", "1"}, {"b", "Fé", "3"}, {"c", "Água", "2"}, {"d", "Bondade", "2"}} {
		writeFileAt(t, filepath.Join(dir, "virtues", v[0]+".md"), virtueFile(v[0], v[1], v[2]))
	}
	var got []string
	for _, v := range mustLoad(t, dir).ListVirtues() {
		got = append(got, v.Title)
		if v.Summary != "R." || v.Group != "cardeal" || v.Nature != "interpretativa" {
			t.Errorf("summary = %+v", v)
		}
	}
	if strings.Join(got, ",") != "Zelo,Água,Bondade,Fé" {
		t.Fatalf("order = %v", got)
	}
}

func TestPackageWithoutVirtuesListsEmpty(t *testing.T) {
	if l := mustLoad(t, basePackage(t)).ListVirtues(); l == nil || len(l) != 0 {
		t.Fatalf("virtues = %#v, want empty non-nil", l)
	}
}

func TestLoadRejectsInconsistentVirtues(t *testing.T) {
	ok := virtueFile("a", "A", "1")
	with := func(old, new string) string { return strings.Replace(ok, old, new, 1) }
	practices := "praticas:\n  - area: Família\n    exemplo: Primeiro exemplo.\n  - area: Internet\n    exemplo: Segundo exemplo.\n"
	cases := []struct {
		name, file, content, want string
	}{
		{"empty id", "a.md", with("id: a", `id: ""`), "id is empty"},
		{"empty title", "a.md", with("title: A", `title: ""`), "title is empty"},
		{"empty summary", "a.md", with("resumo: R.", `resumo: ""`), "resumo is empty"},
		{"empty body", "a.md", with("\n\nEnsino.\n", "\n"), "body is empty"},
		{"empty purpose", "a.md", with("proposito: Propósito.", `proposito: ""`), "proposito is empty"},
		{"unknown group", "a.md", with("grupo: cardeal", "grupo: moral"), "grupo"},
		{"ordem below 1", "a.md", with("ordem: 1", "ordem: 0"), "ordem"},
		{"no ordem", "a.md", with("ordem: 1\n", ""), "ordem"},
		{"no practices", "a.md", with(practices, ""), "praticas"},
		{"practice without area", "a.md", with("area: Família", `area: ""`), "praticas[0]"},
		{"practice without example", "a.md", with("exemplo: Primeiro exemplo.", `exemplo: ""`), "praticas[0]"},
		{"no questions", "a.md", with("exame:\n  - Um?\n  - Dois?\n  - Três?\n", ""), "exame"},
		{"empty question", "a.md", with("  - Um?", `  - ""`), "exame[0]"},
		{"file name differs from id", "b.md", ok, "differs from id"},
		{"missing natureza", "a.md", with("natureza: interpretativa\n", ""), "natureza"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Build(os.DirFS(virtuePackage(t, tc.file, tc.content)))
			if !errors.Is(err, ErrInvalidVirtue) || !strings.Contains(err.Error(), "virtues/"+tc.file) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want ErrInvalidVirtue naming the file and %q", err, tc.want)
			}
		})
	}
}

func TestLoadRejectsRepeatedVirtueID(t *testing.T) {
	dir := virtuePackage(t, "a.md", virtueFile("a", "A", "1"))
	writeFileAt(t, filepath.Join(dir, "virtues", "b.md"), virtueFile("a", "B", "2"))
	if _, err := Build(os.DirFS(dir)); !errors.Is(err, ErrInvalidVirtue) {
		t.Fatalf("err = %v, want ErrInvalidVirtue", err)
	}
}

func TestValidateDocumentVirtue(t *testing.T) {
	good := virtueFile("a", "A", "1")
	if issues := ValidateDocument("virtues/a.md", []byte(good)); len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	issues := ValidateDocument("virtues/a.md", []byte(strings.Replace(good, "resumo: R.", `resumo: ""`, 1)))
	if len(issues) != 1 || issues[0].Path != "virtues/a.md" || issues[0].Code != CodeRequired || issues[0].Field != "resumo" {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestReloadKeepsPreviousVirtuesWhenSummaryEmpty(t *testing.T) {
	m := reloadPackage("A", "")
	m["virtues/a.md"] = &fstest.MapFile{Data: []byte(virtueFile("a", "A", "1"))}
	src := &mapSource{fsys: m}
	rt := openMap(t, src)
	bad := reloadPackage("A", "")
	bad["virtues/a.md"] = &fstest.MapFile{Data: []byte(strings.Replace(virtueFile("a", "A", "1"), "resumo: R.", `resumo: ""`, 1))}
	src.set(bad)
	if err := rt.Reload(t.Context()); err == nil {
		t.Fatal("Reload succeeded, want error")
	}
	if _, err := rt.GetVirtue("a"); err != nil {
		t.Fatalf("previous virtue lost: %v", err)
	}
}

func relatedVirtuePackage(t *testing.T, related string) string {
	t.Helper()
	dir := virtuePackage(t, "a.md", strings.Replace(virtueFile("a", "A", "1"), "---\n\nEnsino.", "relacionados:\n"+related+"---\n\nEnsino.", 1))
	writeFileAt(t, filepath.Join(dir, "saints", "sao-jose.md"), saintFile("sao-jose", "São José", "R.", "K.", "V."))
	writeFileAt(t, filepath.Join(dir, "prayers", "pai-nosso.md"), prayerFile("pai-nosso", "Pai-Nosso", "R.", "Texto."))
	return dir
}

func TestVirtueRelatedItemsKeepDeclaredOrder(t *testing.T) {
	v, err := mustLoad(t, relatedVirtuePackage(t, "  - saint:sao-jose\n  - prayer:pai-nosso\n")).GetVirtue("a")
	if err != nil {
		t.Fatal(err)
	}
	want := []Related{
		{Kind: "saint", ID: "sao-jose", Title: "São José", Path: "/santos/sao-jose"},
		{Kind: "prayer", ID: "pai-nosso", Title: "Pai-Nosso", Path: "/oracoes/pai-nosso"},
	}
	if !reflect.DeepEqual(v.Related, want) {
		t.Errorf("related = %+v", v.Related)
	}
}

func TestVirtueWithMissingRelatedTargetIsABrokenReference(t *testing.T) {
	dir := relatedVirtuePackage(t, "  - saint:inexistente\n")
	if _, err := Build(os.DirFS(dir)); err == nil || !strings.Contains(err.Error(), "virtues/a.md") || !strings.Contains(err.Error(), "relacionados") {
		t.Fatalf("err = %v", err)
	}
	issues := ValidatePackage(os.DirFS(dir))
	if len(issues) != 1 || issues[0].Path != "virtues/a.md" || issues[0].Code != CodeBrokenReference || issues[0].Field != "relacionados" {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestVirtueIsNotARelatedTarget(t *testing.T) {
	dir := relatedVirtuePackage(t, "  - virtue:a\n")
	if _, err := Build(os.DirFS(dir)); err == nil || !strings.Contains(err.Error(), "relacionados") {
		t.Fatalf("err = %v, want invalid related kind", err)
	}
}
