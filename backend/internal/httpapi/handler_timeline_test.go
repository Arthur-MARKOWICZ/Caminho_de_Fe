package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/contenttest"
	"caminho-de-fe/backend/internal/db/dbtest"
)

// timelineTestHandler loads a minimal package plus the given timeline files
// (file name without .md → content).
func timelineTestHandler(t *testing.T, events map[string]string) http.Handler {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, content string) {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join("lessons", "l1.md"), "---\nid: l1\ntitle: L\nnatureza: interpretativa\n---\n\nCorpo.\n")
	write("catalog.yaml", "trails:\n  - id: t\n    title: T\n    courses:\n      - id: c\n        title: C\n        modules:\n          - id: m\n            title: M\n            lessons:\n              - l1\n")
	for id, content := range events {
		write(filepath.Join("timeline", id+".md"), content)
	}
	rt, _, err := contenttest.Open(dir, dbtest.Config(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return newRouter(t, rt, "")
}

func timelineEvent(id, dateYAML string) string {
	return "---\nid: " + id + "\ntitle: Evento " + id + "\nresumo: Resumo " + id + ".\nnatureza: interpretativa\n" + dateYAML + "\n---\n\nExplicação de " + id + ".\n"
}

func TestGetTimelineReturnsChronologicalEventsWithoutBody(t *testing.T) {
	handler := timelineTestHandler(t, map[string]string{
		"a-1054":      timelineEvent("a-1054", "ano: 1054"),
		"b-menos-4":   timelineEvent("b-menos-4", "ano: -4\naproximado: true"),
		"c-1545-1563": timelineEvent("c-1545-1563", "ano: 1545\nanoFim: 1563"),
	})
	rec := serve(t, handler, http.MethodGet, "/api/v1/timeline", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, "bodyMarkdown") {
		t.Fatalf("list carries bodyMarkdown: %s", body)
	}
	if strings.Count(body, `"endYear"`) != 1 {
		t.Fatalf("endYear should appear only on the range event: %s", body)
	}

	tl := decode[Timeline](t, rec)
	wantIDs := []string{"b-menos-4", "a-1054", "c-1545-1563"}
	wantLabels := []string{"c. 4 a.C.", "1054", "1545–1563"}
	if len(tl.Events) != len(wantIDs) {
		t.Fatalf("events = %+v", tl.Events)
	}
	for i, e := range tl.Events {
		if e.Id != wantIDs[i] || e.DateLabel != wantLabels[i] {
			t.Errorf("event %d = %s %q, want %s %q", i, e.Id, e.DateLabel, wantIDs[i], wantLabels[i])
		}
	}
	if tl.Events[0].Year != -4 || !tl.Events[0].Approximate || tl.Events[2].EndYear == nil || *tl.Events[2].EndYear != 1563 {
		t.Errorf("date fields = %+v", tl.Events)
	}
}

func TestGetTimelineEventReturns200AndUnknown404(t *testing.T) {
	handler := timelineTestHandler(t, map[string]string{
		"c-1545-1563": timelineEvent("c-1545-1563", "ano: 1545\nanoFim: 1563"),
	})

	rec := serve(t, handler, http.MethodGet, "/api/v1/timeline/c-1545-1563", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	event := decode[TimelineEvent](t, rec)
	if event.Title != "Evento c-1545-1563" || event.DateLabel != "1545–1563" || event.BodyMarkdown != "Explicação de c-1545-1563." {
		t.Errorf("event = %+v", event)
	}

	rec = serve(t, handler, http.MethodGet, "/api/v1/timeline/inexistente", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if e := decode[Error](t, rec); e.Error != timelineEventNotFound {
		t.Errorf("error = %q", e.Error)
	}
}

func TestGetTimelineEmptyPackageReturnsEmptyList(t *testing.T) {
	handler := timelineTestHandler(t, nil)
	rec := serve(t, handler, http.MethodGet, "/api/v1/timeline", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"events":[]}` {
		t.Fatalf("timeline = %d %s", rec.Code, rec.Body.String())
	}
}
