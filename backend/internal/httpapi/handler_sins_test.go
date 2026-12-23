package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

func sinDoc(id, title, order, extra string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nordem: " + order + "\nresumo: Resumo " + id + ".\ntentacao: Tentação.\nvirtude:\n  nome: Virtude\n  sobre: Sobre.\n" +
		"cotidiano:\n  - Dia.\npassos:\n  - Passo.\nexame:\n  - Pergunta?\nnatureza: doutrinaria\nreferencias:\n  - tipo: catecismo\n    citacao: CIC §1866\n" + extra + "---\n\nCorpo **real**.\n"
}

func TestGetSinsListsByOrderWithoutSession(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{
		"sins/avareza.md": sinDoc("avareza", "Avareza", "2", ""),
		"sins/soberba.md": sinDoc("soberba", "Soberba", "1", ""),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/sins", "")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "bodyMarkdown") {
		t.Fatalf("list = %d %s", rec.Code, rec.Body.String())
	}
	list := decode[SinList](t, rec)
	if len(list.Sins) != 2 || list.Sins[0].Id != "soberba" || list.Sins[1].Id != "avareza" {
		t.Fatalf("sins = %+v", list.Sins)
	}
	if s := list.Sins[0]; s.Title != "Soberba" || s.Summary != "Resumo soberba." || s.Nature != Doutrinaria {
		t.Errorf("summary = %+v", s)
	}
}

func TestGetSinsEmptyPackageReturnsEmptyList(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/sins", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"sins":[]}` {
		t.Fatalf("sins = %d %s", rec.Code, rec.Body.String())
	}
}

func TestGetSinReturnsEveryField(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{
		"sins/inveja.md":       sinDoc("inveja", "Inveja", "3", "relacionados:\n  - prayer:ave-maria\n"),
		"prayers/ave-maria.md": prayerDoc("ave-maria", "Ave-Maria", "", "Texto."),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/sins/inveja", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	s := decode[Sin](t, rec)
	if s.Title != "Inveja" || s.Temptation != "Tentação." || s.Virtue.Name != "Virtude" || s.Virtue.About != "Sobre." || s.BodyMarkdown != "Corpo **real**." {
		t.Errorf("sin = %+v", s)
	}
	if strings.Join(s.DailyLife, "|") != "Dia." || strings.Join(s.Steps, "|") != "Passo." || strings.Join(s.Examination, "|") != "Pergunta?" {
		t.Errorf("lists = %v %v %v", s.DailyLife, s.Steps, s.Examination)
	}
	if s.Editorial.Nature != Doutrinaria || len(s.Editorial.References) != 1 {
		t.Errorf("editorial = %+v", s.Editorial)
	}
	if len(s.Related) != 1 || s.Related[0].Path != "/oracoes/ave-maria" {
		t.Errorf("related = %+v", s.Related)
	}
}

func TestGetSinUnknown404(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/sins/nao-existe", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if e := decode[Error](t, rec); e.Error != "sin_not_found" {
		t.Errorf("error = %q", e.Error)
	}
}
