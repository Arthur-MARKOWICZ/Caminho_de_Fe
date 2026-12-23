package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

func virtueDoc(id, title, group, ordem, extra string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nresumo: Resumo " + id + ".\ngrupo: " + group + "\nordem: " + ordem + "\n" +
		"praticas:\n  - area: Família\n    exemplo: Primeiro.\n  - area: Internet\n    exemplo: Segundo.\n" +
		"proposito: Propósito " + id + ".\nexame:\n  - Um?\n  - Dois?\n" +
		"natureza: doutrinaria\nreferencias:\n  - tipo: magisterio\n    citacao: CIC 1803\n" + extra + "---\n\nEnsino **real**.\n"
}

func TestGetVirtuesListsInOrderWithoutSessionOrPracticalFields(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{
		"virtues/fe.md":        virtueDoc("fe", "Fé", "teologal", "5", ""),
		"virtues/prudencia.md": virtueDoc("prudencia", "Prudência", "cardeal", "1", ""),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/virtues", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	for _, bad := range []string{"bodyMarkdown", "practices", "opposites", "purpose", "examination"} {
		if strings.Contains(rec.Body.String(), bad) {
			t.Errorf("list carries %s: %s", bad, rec.Body.String())
		}
	}
	list := decode[VirtueList](t, rec)
	if len(list.Virtues) != 2 || list.Virtues[0].Id != "prudencia" || list.Virtues[1].Id != "fe" {
		t.Fatalf("virtues = %+v", list.Virtues)
	}
	if v := list.Virtues[1]; v.Title != "Fé" || v.Summary != "Resumo fe." || string(v.Group) != "teologal" || v.Nature != Doutrinaria {
		t.Errorf("summary = %+v", v)
	}
}

func TestGetVirtuesEmptyPackageReturnsEmptyList(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/virtues", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"virtues":[]}` {
		t.Fatalf("virtues = %d %s", rec.Code, rec.Body.String())
	}
}

func TestGetVirtueReturnsFullVirtue(t *testing.T) {
	handler := prayerTestHandler(t, map[string]string{
		"virtues/fe.md":        virtueDoc("fe", "Fé", "teologal", "5", "opostos:\n  falta: Descrença.\nrelacionados:\n  - prayer:ave-maria\n"),
		"prayers/ave-maria.md": prayerDoc("ave-maria", "Ave-Maria", "", "Texto."),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/virtues/fe", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"excess"`) {
		t.Errorf("absent excess exposed: %s", rec.Body.String())
	}
	v := decode[Virtue](t, rec)
	if v.Title != "Fé" || string(v.Group) != "teologal" || v.BodyMarkdown != "Ensino **real**." || v.Purpose != "Propósito fe." {
		t.Errorf("virtue = %+v", v)
	}
	if len(v.Practices) != 2 || v.Practices[0].Area != "Família" || v.Practices[0].Example != "Primeiro." || v.Practices[1].Area != "Internet" {
		t.Errorf("practices = %+v", v.Practices)
	}
	if strings.Join(v.Examination, "|") != "Um?|Dois?" {
		t.Errorf("examination = %v", v.Examination)
	}
	if v.Opposites == nil || v.Opposites.Lack != "Descrença." {
		t.Errorf("opposites = %+v", v.Opposites)
	}
	if v.Editorial.Nature != Doutrinaria || len(v.Editorial.References) != 1 {
		t.Errorf("editorial = %+v", v.Editorial)
	}
	if len(v.Related) != 1 || v.Related[0].Kind != RelatedKindPrayer || v.Related[0].Path != "/oracoes/ave-maria" {
		t.Errorf("related = %+v", v.Related)
	}
}

func TestGetVirtueUnknown404(t *testing.T) {
	rec := serve(t, prayerTestHandler(t, map[string]string{}), http.MethodGet, "/api/v1/virtues/inexistente", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if e := decode[Error](t, rec); e.Error != virtueNotFound {
		t.Errorf("error = %q", e.Error)
	}
}
