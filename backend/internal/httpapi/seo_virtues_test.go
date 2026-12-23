package httpapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/contenttest"
	"caminho-de-fe/backend/internal/db/dbtest"
)

func TestVirtueRoutesHaveMetadataAndSitemapEntries(t *testing.T) {
	dir, webDir := t.TempDir(), t.TempDir()
	write := func(path, content string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "lessons/l1.md"), "---\nid: l1\ntitle: L\nnatureza: interpretativa\n---\n\nCorpo.\n")
	write(filepath.Join(dir, "catalog.yaml"), "trails:\n  - id: t\n    title: T\n    courses:\n      - id: c\n        title: C\n        modules:\n          - id: m\n            title: M\n            lessons:\n              - l1\n")
	write(filepath.Join(dir, "virtues/prudencia.md"), virtueDoc("prudencia", "Prudência", "cardeal", "1", ""))
	index, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(webDir, "index.html"), string(index))
	rt, _, err := contenttest.Open(dir, dbtest.Config(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	h := NewRouterWith(rt, testAuth(rt), webDir, RouterOptions{Logger: quietLogger(), PublicBaseURL: "https://exemplo.test"})

	for path, c := range map[string]struct {
		status int
		want   []string
	}{
		"/virtudes": {200, []string{`<title>Caminhos da Fé</title>`, `canonical" href="https://exemplo.test/virtudes"`}},
		"/virtudes/prudencia": {200, []string{`<title>Prudência · Caminhos da Fé</title>`, `og:description" content="Resumo prudencia."`,
			`canonical" href="https://exemplo.test/virtudes/prudencia"`, `og:type" content="article"`}},
		"/virtudes/nao-existe": {404, []string{`<title>Caminhos da Fé</title>`}},
	} {
		rec := seoGet(h, path)
		body := rec.Body.String()
		if rec.Code != c.status {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, c.status)
		}
		for _, w := range c.want {
			if !strings.Contains(body, w) {
				t.Errorf("GET %s sem %q:\n%s", path, w, body)
			}
		}
		if c.status == 404 && strings.Contains(body, "canonical") {
			t.Errorf("GET %s 404 com canonical", path)
		}
	}

	sitemap := seoGet(h, "/sitemap.xml").Body.String()
	for _, w := range []string{"<loc>https://exemplo.test/virtudes</loc>", "<loc>https://exemplo.test/virtudes/prudencia</loc>"} {
		if !strings.Contains(sitemap, w) {
			t.Errorf("sitemap sem %q:\n%s", w, sitemap)
		}
	}
}
