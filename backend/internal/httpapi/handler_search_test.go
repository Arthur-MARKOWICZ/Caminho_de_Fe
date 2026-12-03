package httpapi

import (
	"net/http"
	"testing"
)

func TestSearchReturnsResultsWithoutAccents(t *testing.T) {
	h := newTestHandler(t)
	rec := serve(t, h, http.MethodGet, "/api/v1/search?q=licao", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	got := decode[SearchResults](t, rec)
	if got.Total == 0 || len(got.Results) != got.Total {
		t.Fatalf("results = %+v", got)
	}
	var sawGlossary bool
	for _, r := range got.Results {
		if r.Kind == SearchResultKindGlossary && r.Id == "licao" && r.Path == "/glossario/licao" && r.Snippet != "" {
			sawGlossary = true
		}
	}
	if !sawGlossary {
		t.Errorf("glossary term licao missing: %+v", got.Results)
	}
}

func TestSearchRejectsShortOrMissingQuery(t *testing.T) {
	h := newTestHandler(t)
	for _, url := range []string{"/api/v1/search", "/api/v1/search?q=a", "/api/v1/search?q=%20a%20"} {
		rec := serve(t, h, http.MethodGet, url, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s status = %d", url, rec.Code)
		}
		if e := decode[Error](t, rec); e.Error != invalidQuery {
			t.Errorf("%s error = %q", url, e.Error)
		}
	}
}

func TestSearchNothingFoundIsEmptyList(t *testing.T) {
	rec := serve(t, newTestHandler(t), http.MethodGet, "/api/v1/search?q=zzzxqj", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if body := rec.Body.String(); body != "{\"results\":[],\"total\":0}\n" && body != "{\"results\":[],\"total\":0}" {
		t.Errorf("body = %q", body)
	}
}
