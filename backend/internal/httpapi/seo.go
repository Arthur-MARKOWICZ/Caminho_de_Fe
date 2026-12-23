package httpapi

import (
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"caminho-de-fe/backend/internal/contentruntime"
)

const (
	siteName       = "Caminhos da Fé"
	defaultDesc    = "Estudo organizado e progressivo do Catolicismo: trilhas, lições com quiz, biblioteca, glossário, linha do tempo e orações."
	ogImagePath    = "/og-default.png"
	descriptionMax = 160
	seoOpen        = "<!--seo-head-->"
	seoClose       = "<!--/seo-head-->"
)

func plainText(markdown string, max int) string { return contentruntime.PlainText(markdown, max) }

// seoMeta são os metadados de uma rota. Path vazio: sem canonical/og:url.
type seoMeta struct {
	Title, Description, Path, Type string
	Status                         int
}

func defaultMeta() seoMeta {
	return seoMeta{Title: siteName, Description: defaultDesc, Type: "website", Status: http.StatusOK}
}

func notFoundMeta() seoMeta {
	m := defaultMeta()
	m.Status = http.StatusNotFound
	return m
}

func pageTitle(parts ...string) string { return strings.Join(append(parts, siteName), " · ") }

// resolveSEO mapeia o caminho (mesma tabela de rotas do App.tsx) aos metadados.
// Só identificador inexistente em rota de conteúdo vira 404.
func resolveSEO(rt *contentruntime.Runtime, urlPath string) seoMeta {
	clean := path.Clean("/" + urlPath)
	seg := strings.Split(strings.Trim(clean, "/"), "/")
	switch {
	case clean == "/" || clean == "/biblioteca" || clean == "/glossario" || clean == "/linha-do-tempo" || clean == "/oracoes" || clean == "/santos" || clean == "/devocoes" || clean == "/virtudes" || clean == "/pecados-capitais":
		m := defaultMeta()
		m.Path = clean
		return m
	case clean == "/privacidade":
		return seoMeta{pageTitle("Privacidade"), "Que dados o Caminhos da Fé guarda, para quê, por quanto tempo e como medimos o uso sem rastrear pessoas.", clean, "website", http.StatusOK}
	case len(seg) == 2 && seg[0] == "biblioteca":
		e, err := rt.GetLibraryEntry(seg[1])
		if err != nil {
			return notFoundMeta()
		}
		desc := plainText(e.Summary, descriptionMax)
		if desc == "" {
			desc = plainText(e.BodyMarkdown, descriptionMax)
		}
		return seoMeta{pageTitle(e.Title), desc, clean, "article", http.StatusOK}
	case len(seg) == 2 && seg[0] == "linha-do-tempo":
		e, err := rt.GetTimelineEvent(seg[1])
		if err != nil {
			return notFoundMeta()
		}
		desc := plainText(e.Summary, descriptionMax)
		if desc == "" {
			desc = plainText(e.BodyMarkdown, descriptionMax)
		}
		return seoMeta{pageTitle(e.Title), desc, clean, "article", http.StatusOK}
	case len(seg) == 2 && seg[0] == "santos":
		s, err := rt.GetSaint(seg[1])
		if err != nil {
			return notFoundMeta()
		}
		return seoMeta{pageTitle(s.Title), plainText(s.Summary, descriptionMax), clean, "article", http.StatusOK}
	case len(seg) == 2 && seg[0] == "pecados-capitais":
		s, err := rt.GetSin(seg[1])
		if err != nil {
			return notFoundMeta()
		}
		return seoMeta{pageTitle(s.Title), plainText(s.Summary, descriptionMax), clean, "article", http.StatusOK}
	case len(seg) == 2 && seg[0] == "devocoes":
		d, err := rt.GetDevotion(seg[1])
		if err != nil {
			return notFoundMeta()
		}
		return seoMeta{pageTitle(d.Title), plainText(d.Summary, descriptionMax), clean, "article", http.StatusOK}
	case len(seg) == 2 && seg[0] == "virtudes":
		v, err := rt.GetVirtue(seg[1])
		if err != nil {
			return notFoundMeta()
		}
		return seoMeta{pageTitle(v.Title), plainText(v.Summary, descriptionMax), clean, "article", http.StatusOK}
	case len(seg) == 2 && seg[0] == "oracoes":
		p, err := rt.GetPrayer(seg[1])
		if err != nil {
			return notFoundMeta()
		}
		return seoMeta{pageTitle(p.Title), plainText(p.Summary, descriptionMax), clean, "article", http.StatusOK}
	case len(seg) == 2 && seg[0] == "glossario":
		for _, t := range rt.ListGlossary() {
			if t.ID == seg[1] {
				return seoMeta{pageTitle(t.Term), plainText(t.DefinitionMarkdown, descriptionMax), clean, "article", http.StatusOK}
			}
		}
		return notFoundMeta()
	case len(seg) == 8 && seg[0] == "trilhas" && seg[2] == "cursos" && seg[4] == "modulos" && seg[6] == "licoes":
		l, err := rt.GetLesson(seg[7])
		if err != nil {
			return notFoundMeta()
		}
		p := rt.LessonPaths()[l.ID]
		if p == "" {
			p = clean
		}
		return seoMeta{pageTitle(l.Title), plainText(l.BodyMarkdown, descriptionMax), p, "article", http.StatusOK}
	}
	return defaultMeta()
}

// head monta o bloco de tags; sem origem, omite canonical, og:url e og:image.
func (m seoMeta) head(baseURL string) string {
	e := html.EscapeString
	var b strings.Builder
	tag := func(format string, v ...any) {
		for i := range v {
			if str, ok := v[i].(string); ok {
				v[i] = e(str)
			}
		}
		b.WriteString("    " + fmt.Sprintf(format, v...) + "\n")
	}
	tag(`<title>%s</title>`, m.Title)
	tag(`<meta name="description" content="%s" />`, m.Description)
	tag(`<meta property="og:site_name" content="%s" />`, siteName)
	tag(`<meta property="og:locale" content="pt_BR" />`)
	tag(`<meta property="og:type" content="%s" />`, m.Type)
	tag(`<meta property="og:title" content="%s" />`, m.Title)
	tag(`<meta property="og:description" content="%s" />`, m.Description)
	tag(`<meta name="twitter:card" content="summary_large_image" />`)
	tag(`<meta name="twitter:title" content="%s" />`, m.Title)
	tag(`<meta name="twitter:description" content="%s" />`, m.Description)
	if baseURL != "" {
		tag(`<meta property="og:image" content="%s" />`, baseURL+ogImagePath)
		tag(`<meta name="twitter:image" content="%s" />`, baseURL+ogImagePath)
		if m.Path != "" {
			tag(`<link rel="canonical" href="%s" />`, baseURL+m.Path)
			tag(`<meta property="og:url" content="%s" />`, baseURL+m.Path)
		}
	}
	return b.String()
}

// indexTemplate guarda o index.html lido do disco, recarregado quando o mtime muda.
type indexTemplate struct {
	path string
	mu   sync.Mutex
	mod  time.Time
	body string
}

func (t *indexTemplate) load() (string, bool) {
	info, err := os.Stat(t.path)
	if err != nil {
		return "", false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.body == "" || !info.ModTime().Equal(t.mod) {
		raw, err := os.ReadFile(t.path)
		if err != nil {
			return "", false
		}
		t.body, t.mod = string(raw), info.ModTime()
	}
	return t.body, true
}

// render troca o bloco <!--seo-head-->…<!--/seo-head--> pelas tags da rota.
func (t *indexTemplate) render(m seoMeta, baseURL string) ([]byte, bool) {
	body, ok := t.load()
	if !ok {
		return nil, false
	}
	start := strings.Index(body, seoOpen)
	end := strings.Index(body, seoClose)
	if start < 0 || end < start {
		return []byte(body), true
	}
	return []byte(body[:start] + strings.TrimLeft(m.head(baseURL), " ") + "    " + body[end+len(seoClose):]), true
}

func serveIndex(w http.ResponseWriter, tpl *indexTemplate, rt *contentruntime.Runtime, baseURL, urlPath string) bool {
	meta := resolveSEO(rt, urlPath)
	out, ok := tpl.render(meta, baseURL)
	if !ok {
		return false
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(meta.Status)
	_, _ = w.Write(out)
	return true
}

func robotsTxt(baseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		out := "User-agent: *\nAllow: /\nDisallow: /admin\nDisallow: /api/\nDisallow: /busca\n"
		if baseURL != "" {
			out += "\nSitemap: " + baseURL + "/sitemap.xml\n"
		}
		_, _ = w.Write([]byte(out))
	}
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

type sitemapDoc struct {
	XMLName xml.Name     `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URLs    []sitemapURL `xml:"url"`
}

func sitemapXML(rt *contentruntime.Runtime, baseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if baseURL == "" {
			http.NotFound(w, r)
			return
		}
		paths := []string{"/", "/biblioteca", "/glossario", "/linha-do-tempo", "/oracoes", "/santos", "/devocoes", "/virtudes", "/pecados-capitais", "/privacidade"}
		catalog, _ := rt.GetCatalog()
		lessons := rt.LessonPaths()
		for _, t := range catalog.Trails {
			for _, c := range t.Courses {
				for _, m := range c.Modules {
					for _, l := range m.Lessons {
						if p, ok := lessons[l.ID]; ok {
							paths = append(paths, p)
							delete(lessons, l.ID) // lição repetida entra só na primeira posição
						}
					}
				}
			}
		}
		for _, e := range rt.ListLibrary().Entries {
			paths = append(paths, "/biblioteca/"+e.ID)
		}
		for _, t := range rt.ListGlossary() {
			paths = append(paths, "/glossario/"+t.ID)
		}
		for _, e := range rt.ListTimeline() {
			paths = append(paths, "/linha-do-tempo/"+e.ID)
		}
		for _, p := range rt.ListPrayers() {
			paths = append(paths, "/oracoes/"+p.ID)
		}
		for _, s := range rt.ListSaints() {
			paths = append(paths, "/santos/"+s.ID)
		}
		for _, s := range rt.ListSins() {
			paths = append(paths, "/pecados-capitais/"+s.ID)
		}
		for _, d := range rt.ListDevotions() {
			paths = append(paths, "/devocoes/"+d.ID)
		}
		for _, v := range rt.ListVirtues() {
			paths = append(paths, "/virtudes/"+v.ID)
		}
		doc := sitemapDoc{}
		for _, p := range paths {
			doc.URLs = append(doc.URLs, sitemapURL{Loc: baseURL + p})
		}
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		_, _ = w.Write([]byte(xml.Header))
		_ = xml.NewEncoder(w).Encode(doc)
	}
}
