package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/contenttest"
	"caminho-de-fe/backend/internal/db/dbtest"
)

func TestPlainText(t *testing.T) {
	cases := []struct {
		name, in string
		max      int
		want     string
	}{
		{"negrito e itálico", "Um **forte** e _suave_ texto", 160, "Um forte e suave texto"},
		{"lista", "- um\n- dois\n1. três", 160, "um dois três"},
		{"link e imagem", "Veja [o Catecismo](https://x.org/a_b) e ![foto](f.png).", 160, "Veja o Catecismo e foto."},
		{"título e citação", "# Título\n\n> citação", 160, "Título citação"},
		{"truncamento em palavra", "alfa beta gama delta", 12, "alfa beta…"},
		{"cabe", "curto", 160, "curto"},
	}
	for _, c := range cases {
		if got := plainText(c.in, c.max); got != c.want {
			t.Errorf("%s: plainText(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}

func TestHeadEscapesAndOmitsOrigin(t *testing.T) {
	m := seoMeta{Title: `A "b" <c>`, Description: `x" onload="y`, Path: "/biblioteca/a", Type: "article"}
	withBase := m.head("https://exemplo.test")
	for _, bad := range []string{`A "b" <c>`, `x" onload="y`} {
		if strings.Contains(withBase, bad) {
			t.Errorf("head contém valor cru %q:\n%s", bad, withBase)
		}
	}
	for _, want := range []string{
		`<title>A &#34;b&#34; &lt;c&gt;</title>`,
		`<link rel="canonical" href="https://exemplo.test/biblioteca/a" />`,
		`og:url" content="https://exemplo.test/biblioteca/a"`,
		`og:image" content="https://exemplo.test/og-default.png"`,
	} {
		if !strings.Contains(withBase, want) {
			t.Errorf("head sem %q:\n%s", want, withBase)
		}
	}
	noBase := m.head("")
	for _, bad := range []string{"canonical", "og:url", "og:image", "twitter:image", "http"} {
		if strings.Contains(noBase, bad) {
			t.Errorf("head sem origem contém %q:\n%s", bad, noBase)
		}
	}
}

func newSEOHandler(t *testing.T, baseURL string) http.Handler {
	t.Helper()
	webDir := t.TempDir()
	index, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), index, 0o644); err != nil {
		t.Fatal(err)
	}
	rt, _, err := contenttest.Open(fixtureContentDir(t), dbtest.Config(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return NewRouterWith(rt, testAuth(rt), webDir, RouterOptions{Logger: quietLogger(), PublicBaseURL: baseURL})
}

func seoGet(h http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestSPAInjectsRouteMetadata(t *testing.T) {
	h := newSEOHandler(t, "https://exemplo.test")
	lessonPath := "/trilhas/esboco/cursos/primeiros-passos/modulos/bem-vindo/licoes/"
	cases := []struct {
		path   string
		status int
		want   []string
	}{
		{"/", 200, []string{`<title>Caminhos da Fé</title>`, `og:image" content="https://exemplo.test/og-default.png"`, `twitter:card`, `canonical" href="https://exemplo.test/"`}},
		{"/biblioteca/como-usar-a-biblioteca", 200, []string{`<title>Como usar a biblioteca · Caminhos da Fé</title>`, `og:description" content="A biblioteca reúne textos`, `canonical" href="https://exemplo.test/biblioteca/como-usar-a-biblioteca"`, `og:type" content="article"`}},
		{"/linha-do-tempo/ideia-do-caminhos-da-fe", 200, []string{`<title>A ideia do Caminhos da Fé ·`}},
		{"/glossario/modulo", 200, []string{`<title>Módulo · Caminhos da Fé</title>`, `content="Parte de um curso que agrupa algumas lições em sequência.`, `canonical" href="https://exemplo.test/glossario/modulo"`}},
		{lessonPath + "primeira-licao", 200, []string{`<title>Bem-vindo ao Caminhos da Fé ·`, `canonical" href="https://exemplo.test` + lessonPath + `primeira-licao"`}},
		// lição em duas trilhas: canonical é a primeira posição no catálogo
		{"/trilhas/navegacao/cursos/catalogo/modulos/exploracao/licoes/explorar-o-catalogo", 200, []string{`canonical" href="https://exemplo.test` + lessonPath + `explorar-o-catalogo"`}},
		{"/biblioteca/nao-existe", 404, []string{`<title>Caminhos da Fé</title>`, `<div id="root">`}},
		{"/glossario/nao-existe", 404, nil},
		{"/privacidade", 200, []string{`<title>Privacidade · Caminhos da Fé</title>`, `rel="canonical" href="https://exemplo.test/privacidade"`}},
		{"/oracoes", 200, []string{`<title>Caminhos da Fé</title>`, `canonical" href="https://exemplo.test/oracoes"`}},
		{"/oracoes/oracao-de-exemplo", 200, []string{`<title>Oração de Exemplo · Caminhos da Fé</title>`, `og:description" content="Oração fictícia que existe só para testar o pacote."`, `canonical" href="https://exemplo.test/oracoes/oracao-de-exemplo"`, `og:type" content="article"`}},
		{"/santos", 200, []string{`<title>Caminhos da Fé</title>`, `canonical" href="https://exemplo.test/santos"`}},
		{"/santos/santa-de-exemplo", 200, []string{`<title>Santa de Exemplo · Caminhos da Fé</title>`, `og:description" content="Santa fictícia que existe só para testar o pacote."`, `canonical" href="https://exemplo.test/santos/santa-de-exemplo"`, `og:type" content="article"`}},
		{"/pecados-capitais", 200, []string{`canonical" href="https://exemplo.test/pecados-capitais"`}},
		{"/pecados-capitais/pecado-de-exemplo", 200, []string{`<title>Vício de Exemplo · Caminhos da Fé</title>`, `og:description" content="Pecado fictício que existe só para testar o pacote."`, `canonical" href="https://exemplo.test/pecados-capitais/pecado-de-exemplo"`, `og:type" content="article"`}},
		{"/pecados-capitais/nao-existe", 404, []string{`<title>Caminhos da Fé</title>`}},
		{"/santos/nao-existe", 404, []string{`<title>Caminhos da Fé</title>`}},
		{"/devocoes", 200, []string{`<title>Caminhos da Fé</title>`, `canonical" href="https://exemplo.test/devocoes"`}},
		{"/devocoes/devocao-de-exemplo", 200, []string{`<title>Devoção de Exemplo · Caminhos da Fé</title>`, `og:description" content="Devoção fictícia que existe só para testar o pacote."`, `canonical" href="https://exemplo.test/devocoes/devocao-de-exemplo"`, `og:type" content="article"`}},
		{"/devocoes/nao-existe", 404, []string{`<title>Caminhos da Fé</title>`}},
		{"/oracoes/nao-existe", 404, []string{`<title>Caminhos da Fé</title>`}},
		{"/linha-do-tempo/nao-existe", 404, nil},
		{lessonPath + "nao-existe", 404, nil},
		{"/entrar", 200, []string{`<title>Caminhos da Fé</title>`}},
	}
	for _, c := range cases {
		rec := seoGet(h, c.path)
		if rec.Code != c.status {
			t.Errorf("GET %s = %d, want %d", c.path, rec.Code, c.status)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("GET %s Cache-Control = %q", c.path, got)
		}
		body := rec.Body.String()
		if strings.Count(body, "<title>") != 1 || strings.Count(body, `property="og:title"`) != 1 {
			t.Errorf("GET %s: tags duplicadas:\n%s", c.path, body)
		}
		for _, w := range c.want {
			if !strings.Contains(body, w) {
				t.Errorf("GET %s sem %q:\n%s", c.path, w, body)
			}
		}
		if c.status == 404 && strings.Contains(body, "canonical") {
			t.Errorf("GET %s 404 com canonical", c.path)
		}
	}
}

func TestSPAWithoutOriginOmitsAbsoluteURLs(t *testing.T) {
	h := newSEOHandler(t, "")
	body := seoGet(h, "/biblioteca/como-usar-a-biblioteca").Body.String()
	for _, bad := range []string{"canonical", "og:url", "og:image", "twitter:image"} {
		if strings.Contains(body, bad) {
			t.Errorf("sem origem, HTML contém %q", bad)
		}
	}
	if !strings.Contains(body, "<title>Como usar a biblioteca") {
		t.Errorf("título ausente:\n%s", body)
	}
	if rec := seoGet(h, "/sitemap.xml"); rec.Code != 404 {
		t.Errorf("sitemap sem origem = %d, want 404", rec.Code)
	}
}

func TestRobotsAndSitemap(t *testing.T) {
	h := newSEOHandler(t, "https://exemplo.test")
	robots := seoGet(h, "/robots.txt")
	if ct := robots.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("robots Content-Type = %q", ct)
	}
	for _, w := range []string{"Disallow: /admin", "Disallow: /api/", "Disallow: /busca", "Sitemap: https://exemplo.test/sitemap.xml"} {
		if !strings.Contains(robots.Body.String(), w) {
			t.Errorf("robots sem %q:\n%s", w, robots.Body.String())
		}
	}
	if body := seoGet(newSEOHandler(t, ""), "/robots.txt").Body.String(); strings.Contains(body, "Sitemap:") {
		t.Errorf("robots sem origem tem Sitemap:\n%s", body)
	}

	sm := seoGet(h, "/sitemap.xml")
	if sm.Code != 200 || !strings.HasPrefix(sm.Header().Get("Content-Type"), "application/xml") {
		t.Fatalf("sitemap = %d %q", sm.Code, sm.Header().Get("Content-Type"))
	}
	body := sm.Body.String()
	for _, w := range []string{
		"<loc>https://exemplo.test/</loc>",
		"<loc>https://exemplo.test/privacidade</loc>",
		"<loc>https://exemplo.test/biblioteca/como-usar-a-biblioteca</loc>",
		"<loc>https://exemplo.test/glossario/modulo</loc>",
		"<loc>https://exemplo.test/oracoes</loc>",
		"<loc>https://exemplo.test/oracoes/oracao-de-exemplo</loc>",
		"<loc>https://exemplo.test/devocoes</loc>",
		"<loc>https://exemplo.test/devocoes/devocao-de-exemplo</loc>",
		"<loc>https://exemplo.test/santos</loc>",
		"<loc>https://exemplo.test/pecados-capitais</loc>",
		"<loc>https://exemplo.test/pecados-capitais/pecado-de-exemplo</loc>",
		"<loc>https://exemplo.test/santos/santa-de-exemplo</loc>",
		"<loc>https://exemplo.test/linha-do-tempo/ideia-do-caminhos-da-fe</loc>",
		"<loc>https://exemplo.test/trilhas/esboco/cursos/primeiros-passos/modulos/bem-vindo/licoes/primeira-licao</loc>",
	} {
		if !strings.Contains(body, w) {
			t.Errorf("sitemap sem %q:\n%s", w, body)
		}
	}
	if n := strings.Count(body, "licoes/explorar-o-catalogo<"); n != 1 {
		t.Errorf("lição repetida aparece %d vezes no sitemap", n)
	}
	for _, bad := range []string{"/entrar", "/favoritos", "/revisar", "/admin", "/quiz", "/busca"} {
		if strings.Contains(body, bad) {
			t.Errorf("sitemap contém %q", bad)
		}
	}
}

func TestSPAEscapesPrayerAndSaintTitleWithMarkupCharacters(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, content string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("lessons/l1.md", "---\nid: l1\ntitle: L\nnatureza: interpretativa\n---\n\nCorpo.\n")
	write("catalog.yaml", "trails:\n  - id: t\n    title: T\n    courses:\n      - id: c\n        title: C\n        modules:\n          - id: m\n            title: M\n            lessons:\n              - l1\n")
	write("saints/y.md", "---\nid: y\ntitle: 'S <b>\"y\"</b> & z'\nresumo: 'R.'\nconhecidoPor: K.\nnatureza: historica\n---\n\nTexto.\n")
	write("devotions/d.md", "---\nid: d\ntitle: 'D <b>\"d\"</b> & w'\nresumo: 'R.'\nnatureza: interpretativa\nabertura:\n  - instrucao: Pause.\n---\n\nTexto.\n")
	write("prayers/x.md", "---\nid: x\ntitle: 'A <b>\"x\"</b> & y'\nresumo: 'Resumo <i>com</i> \"aspas\".'\nnatureza: interpretativa\n---\n\nTexto.\n")
	rt, _, err := contenttest.Open(dir, dbtest.Config(t))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	webDir := t.TempDir()
	index, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), index, 0o644); err != nil {
		t.Fatal(err)
	}
	h := NewRouterWith(rt, testAuth(rt), webDir, RouterOptions{Logger: quietLogger(), PublicBaseURL: "https://exemplo.test"})
	body := seoGet(h, "/oracoes/x").Body.String()
	for _, bad := range []string{"<b>", "</b>", `"x"`} {
		if strings.Contains(body, bad) {
			t.Errorf("HTML contém valor cru %q:\n%s", bad, body)
		}
	}
	if !strings.Contains(body, "<title>A &lt;b&gt;&#34;x&#34;&lt;/b&gt; &amp; y · Caminhos da Fé</title>") {
		t.Errorf("título escapado ausente:\n%s", body)
	}
	body = seoGet(h, "/devocoes/d").Body.String()
	if strings.Contains(body, "<b>") || !strings.Contains(body, "<title>D &lt;b&gt;&#34;d&#34;&lt;/b&gt; &amp; w · Caminhos da Fé</title>") {
		t.Errorf("título de devoção não escapado:\n%s", body)
	}
	body = seoGet(h, "/santos/y").Body.String()
	if strings.Contains(body, "<b>") || !strings.Contains(body, "<title>S &lt;b&gt;&#34;y&#34;&lt;/b&gt; &amp; z · Caminhos da Fé</title>") {
		t.Errorf("título de santo não escapado:\n%s", body)
	}
}

// The tab icon: the head declares the SVG and the two PNG fallbacks, and the
// files exist in web/public (vite copies them to the served root).
func TestIndexDeclaresTabIconsAndTheyExist(t *testing.T) {
	index, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ link, file string }{
		{`rel="icon" type="image/svg+xml" href="/favicon.svg"`, "favicon.svg"},
		{`rel="icon" type="image/png" sizes="32x32" href="/favicon-32.png"`, "favicon-32.png"},
		{`rel="apple-touch-icon" sizes="180x180" href="/apple-touch-icon.png"`, "apple-touch-icon.png"},
	} {
		if !strings.Contains(string(index), c.link) {
			t.Errorf("index.html sem %s", c.link)
		}
		if info, err := os.Stat(filepath.Join("..", "..", "..", "web", "public", c.file)); err != nil || info.Size() == 0 {
			t.Errorf("web/public/%s ausente ou vazio: %v", c.file, err)
		}
	}
}
