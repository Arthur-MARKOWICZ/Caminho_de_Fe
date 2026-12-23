package contentruntime

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func sinFile(id, title, order string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nordem: " + order + "\nresumo: R.\ntentacao: T.\nvirtude:\n  nome: N\n  sobre: S\n" +
		"cotidiano:\n  - C\npassos:\n  - P\nexame:\n  - E\nnatureza: doutrinaria\n---\n\nCorpo.\n"
}

func TestGetSinExposesEveryFieldWithResolvedRelated(t *testing.T) {
	s, err := fixtureRuntime(t).GetSin("pecado-de-exemplo")
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "Vício de Exemplo" || s.Summary != "Pecado fictício que existe só para testar o pacote." || s.Editorial.Nature != "doutrinaria" {
		t.Errorf("sin = %+v", s)
	}
	if s.Temptation != "Sentir a tentação fictícia não é pecar." || s.Virtue.Name != "Virtude Fictícia" || s.Virtue.About != "Virtude inventada para o teste." {
		t.Errorf("temptation/virtue = %q %+v", s.Temptation, s.Virtue)
	}
	if strings.Join(s.DailyLife, "|") != "Exemplo fictício do dia a dia." || strings.Join(s.Steps, "|") != "Passo fictício." || strings.Join(s.Examination, "|") != "Fiz algo fictício?" {
		t.Errorf("lists = %v %v %v", s.DailyLife, s.Steps, s.Examination)
	}
	if s.BodyMarkdown != "Explicação **fictícia** do vício." {
		t.Errorf("body = %q", s.BodyMarkdown)
	}
	if len(s.Related) != 1 || s.Related[0].Path != "/oracoes/oracao-de-exemplo" || s.Related[0].Title != "Oração de Exemplo" {
		t.Errorf("related = %+v", s.Related)
	}
}

func TestGetSinUnknownReturnsNotFound(t *testing.T) {
	if _, err := fixtureRuntime(t).GetSin("inexistente"); !errors.Is(err, ErrSinNotFound) {
		t.Fatalf("err = %v, want ErrSinNotFound", err)
	}
}

func TestListSinsFollowsOrdemNotTitle(t *testing.T) {
	m := fixtureFS(t)
	delete(m, "sins/pecado-de-exemplo.md")
	for id, order := range map[string]string{"a": "3", "b": "1", "c": "2"} {
		m["sins/"+id+".md"] = &fstest.MapFile{Data: []byte(sinFile(id, strings.ToUpper(id), order))}
	}
	pkg, err := Build(m)
	if err != nil {
		t.Fatal(err)
	}
	rt := &Runtime{}
	rt.pkg.Store(pkg)
	var got []string
	for _, s := range rt.ListSins() {
		got = append(got, s.ID)
	}
	if strings.Join(got, ",") != "b,c,a" {
		t.Fatalf("order = %v", got)
	}
}

func TestPackageWithoutSinsListsEmpty(t *testing.T) {
	if l := mustLoad(t, basePackage(t)).ListSins(); l == nil || len(l) != 0 {
		t.Fatalf("sins = %#v, want empty non-nil", l)
	}
}

func TestLoadRejectsInconsistentSins(t *testing.T) {
	ok := sinFile("a", "A", "1")
	swap := func(old, new string) string { return strings.Replace(ok, old, new, 1) }
	cases := []struct{ name, content, want string }{
		{"empty id", swap("id: a", `id: ""`), "id"},
		{"empty title", swap("title: A", `title: ""`), "title"},
		{"empty resumo", swap("resumo: R.", `resumo: " "`), "resumo"},
		{"empty tentacao", swap("tentacao: T.", `tentacao: ""`), "tentacao"},
		{"empty virtue name", swap("nome: N", `nome: ""`), "virtude"},
		{"empty virtue about", swap("sobre: S", `sobre: ""`), "virtude"},
		{"empty cotidiano", swap("cotidiano:\n  - C", "cotidiano: []"), "cotidiano"},
		{"blank passos", swap("- P", `- " "`), "passos"},
		{"empty exame", swap("exame:\n  - E", "exame: []"), "exame"},
		{"empty body", swap("Corpo.", ""), "body"},
		{"zero ordem", swap("ordem: 1", "ordem: 0"), "ordem"},
		{"negative ordem", swap("ordem: 1", "ordem: -2"), "ordem"},
		{"file name differs from id", swap("id: a", "id: outro"), "differs from id"},
		{"broken related", swap("natureza:", "relacionados:\n  - prayer:nao-existe\nnatureza:"), "nao-existe"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := basePackage(t)
			writeFileAt(t, filepath.Join(dir, "sins", "a.md"), tc.content)
			_, err := Build(os.DirFS(dir))
			if err == nil || !strings.Contains(err.Error(), "sins/a.md") || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to name sins/a.md and %q", err, tc.want)
			}
		})
	}
}

func TestLoadRejectsRepeatedSinOrder(t *testing.T) {
	dir := basePackage(t)
	writeFileAt(t, filepath.Join(dir, "sins", "a.md"), sinFile("a", "A", "1"))
	writeFileAt(t, filepath.Join(dir, "sins", "b.md"), sinFile("b", "B", "1"))
	if _, err := Build(os.DirFS(dir)); !errors.Is(err, ErrInvalidSin) || !strings.Contains(err.Error(), "sins/") {
		t.Fatalf("err = %v, want ErrInvalidSin naming a file", err)
	}
}

func TestValidateDocumentSin(t *testing.T) {
	if issues := ValidateDocument("sins/a.md", []byte(sinFile("a", "A", "1"))); len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	bad := strings.Replace(sinFile("a", "A", "1"), "exame:\n  - E", "exame: []", 1)
	issues := ValidateDocument("sins/a.md", []byte(bad))
	if len(issues) != 1 || issues[0].Path != "sins/a.md" || issues[0].Code != CodeRequired || issues[0].Field != "exame" {
		t.Fatalf("issues = %+v", issues)
	}
}
