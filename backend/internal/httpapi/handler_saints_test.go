package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

func saintDoc(id, title, extra, body string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nresumo: Resumo " + id + ".\nconhecidoPor: Conhecido " + id + ".\nnatureza: historica\nreferencias:\n  - tipo: magisterio\n    citacao: Doc 1\n" + extra + "---\n\n" + body + "\n"
}

func TestGetSaintsListsAlphabeticallyWithoutSession(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{
		"saints/santo-antonio.md": saintDoc("santo-antonio", "Santo Antônio", "", "Vida."),
		"saints/santa-clara.md":   saintDoc("santa-clara", "Santa Clara", "", "Vida."),
		"saints/santo-agost.md":   saintDoc("santo-agost", "Santo Agostinho", "", "Vida."),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/saints", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "bodyMarkdown") {
		t.Fatalf("list carries bodyMarkdown: %s", rec.Body.String())
	}
	list := decode[SaintList](t, rec)
	if len(list.Saints) != 3 || list.Saints[0].Id != "santa-clara" || list.Saints[1].Id != "santo-agost" || list.Saints[2].Id != "santo-antonio" {
		t.Fatalf("saints = %+v", list.Saints)
	}
	if s := list.Saints[0]; s.Title != "Santa Clara" || s.Summary != "Resumo santa-clara." || s.Nature != Historica {
		t.Errorf("summary = %+v", s)
	}
}

func TestGetSaintsEmptyPackageReturnsEmptyList(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/saints", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"saints":[]}` {
		t.Fatalf("saints = %d %s", rec.Code, rec.Body.String())
	}
}

func TestGetSaintReturnsFullSaintWithOptionalFields(t *testing.T) {
	extra := "epoca: séc. XIII\npatronato:\n  - Itália\n  - Ecologia\ntradicao: Conta a tradição.\n" +
		"obras:\n  - titulo: Cântico\n    sobre: Louva a criação.\noracao:\n  nome: Oração da Paz\n  sobre: Pede paz.\nrelacionados:\n  - prayer:ave-maria\n"
	handler := prayerTestHandler(t, map[string]string{
		"saints/sao-francisco.md": saintDoc("sao-francisco", "São Francisco", extra, "Vida **real**."),
		"prayers/ave-maria.md":    prayerDoc("ave-maria", "Ave-Maria", "", "Texto."),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/saints/sao-francisco", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	s := decode[Saint](t, rec)
	if s.Title != "São Francisco" || s.KnownFor != "Conhecido sao-francisco." || s.BodyMarkdown != "Vida **real**." {
		t.Errorf("saint = %+v", s)
	}
	if s.Epoch == nil || *s.Epoch != "séc. XIII" || s.Tradition == nil || *s.Tradition != "Conta a tradição." {
		t.Errorf("epoch/tradition = %v / %v", s.Epoch, s.Tradition)
	}
	if strings.Join(s.Patronage, ",") != "Itália,Ecologia" {
		t.Errorf("patronage = %v", s.Patronage)
	}
	if len(s.Works) != 1 || s.Works[0].Title != "Cântico" || s.Works[0].About != "Louva a criação." {
		t.Errorf("works = %+v", s.Works)
	}
	if s.Prayer == nil || s.Prayer.Name != "Oração da Paz" || s.Prayer.About != "Pede paz." {
		t.Errorf("prayer = %+v", s.Prayer)
	}
	if s.Editorial.Nature != Historica || len(s.Editorial.References) != 1 || s.Editorial.References[0].Kind != "magisterio" {
		t.Errorf("editorial = %+v", s.Editorial)
	}
	if len(s.Related) != 1 || s.Related[0].Kind != RelatedKindPrayer || s.Related[0].Path != "/oracoes/ave-maria" {
		t.Errorf("related = %+v", s.Related)
	}
}

func TestGetSaintOmitsAbsentOptionalFieldsAndKeepsEmptyArrays(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{"saints/x.md": saintDoc("x", "X", "", "Vida.")})
	body := serve(t, handler, http.MethodGet, "/api/v1/saints/x", "").Body.String()
	for _, bad := range []string{`"epoch"`, `"tradition"`, `"prayer"`} {
		if strings.Contains(body, bad) {
			t.Errorf("body carries %s: %s", bad, body)
		}
	}
	for _, want := range []string{`"patronage":[]`, `"works":[]`, `"related":[]`} {
		if !strings.Contains(body, want) {
			t.Errorf("body lacks %s: %s", want, body)
		}
	}
}

func TestGetSaintUnknown404(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/saints/inexistente", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if e := decode[Error](t, rec); e.Error != saintNotFound {
		t.Errorf("error = %q", e.Error)
	}
}
