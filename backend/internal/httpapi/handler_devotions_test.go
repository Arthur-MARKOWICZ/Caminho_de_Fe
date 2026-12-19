package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

func devotionDoc(id, title, extra string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nresumo: Resumo " + id + ".\nnatureza: doutrinaria\nreferencias:\n  - tipo: magisterio\n    citacao: Doc 1\n" + extra + "---\n\nExplicação.\n"
}

func TestGetDevotionsListsAlphabeticallyWithoutSession(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{
		"devotions/terco.md":   devotionDoc("terco", "Terço", ""),
		"devotions/angelus.md": devotionDoc("angelus", "Ângelus", ""),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/devotions", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, bad := range []string{"bodyMarkdown", "opening", "groups"} {
		if strings.Contains(body, bad) {
			t.Fatalf("list carries %s: %s", bad, body)
		}
	}
	list := decode[DevotionList](t, rec)
	if len(list.Devotions) != 2 || list.Devotions[0].Id != "angelus" || list.Devotions[1].Id != "terco" || list.Devotions[1].Nature != Doutrinaria {
		t.Fatalf("devotions = %+v", list.Devotions)
	}
}

func TestGetDevotionsEmptyPackageReturnsEmptyList(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/devotions", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"devotions":[]}` {
		t.Fatalf("devotions = %d %s", rec.Code, rec.Body.String())
	}
}

func TestGetDevotionReturnsResolvedStepsGroupsAndEditorial(t *testing.T) {
	extra := "abertura:\n  - oracao: ave-maria\n    vezes: 3\n  - instrucao: Faça silêncio.\n" +
		"dezena:\n  - oracao: ave-maria\n    vezes: 10\n" +
		"grupos:\n  - id: g\n    nome: Grupo\n    dias: [1, 6]\n    misterios:\n      - titulo: M\n        referencia: Lc 1,26-38\n"
	handler := prayerTestHandler(t, map[string]string{
		"devotions/terco.md":   devotionDoc("terco", "Terço", extra),
		"prayers/ave-maria.md": prayerDoc("ave-maria", "Ave-Maria", "", "Texto da oração."),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/devotions/terco", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	d := decode[Devotion](t, rec)
	if d.Title != "Terço" || d.BodyMarkdown != "Explicação." || d.Editorial.Nature != Doutrinaria || len(d.Editorial.References) != 1 {
		t.Errorf("devotion = %+v", d)
	}
	if len(d.Opening) != 2 || d.Opening[0].Prayer == nil || d.Opening[0].Prayer.Title != "Ave-Maria" || d.Opening[0].Prayer.BodyMarkdown != "Texto da oração." || d.Opening[0].Times != 3 {
		t.Errorf("opening = %+v", d.Opening)
	}
	if s := d.Opening[1]; s.Prayer != nil || s.Instruction == nil || *s.Instruction != "Faça silêncio." || s.Times != 1 {
		t.Errorf("instruction step = %+v", s)
	}
	if len(d.Decade) != 1 || d.Decade[0].Times != 10 || len(d.Closing) != 0 {
		t.Errorf("decade/closing = %+v / %+v", d.Decade, d.Closing)
	}
	if len(d.Groups) != 1 || d.Groups[0].Id != "g" || len(d.Groups[0].Weekdays) != 2 || d.Groups[0].Mysteries[0].Reference != "Lc 1,26-38" {
		t.Errorf("groups = %+v", d.Groups)
	}
}

func TestGetDevotionWithoutGroupsKeepsEmptyArrays(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{"devotions/x.md": devotionDoc("x", "X", "abertura:\n  - instrucao: Pause.\n")})
	body := serve(t, handler, http.MethodGet, "/api/v1/devotions/x", "").Body.String()
	for _, want := range []string{`"groups":[]`, `"decade":[]`, `"closing":[]`} {
		if !strings.Contains(body, want) {
			t.Errorf("body lacks %s: %s", want, body)
		}
	}
}

func TestGetDevotionUnknown404(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/devotions/inexistente", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if e := decode[Error](t, rec); e.Error != devotionNotFound {
		t.Errorf("error = %q", e.Error)
	}
}
