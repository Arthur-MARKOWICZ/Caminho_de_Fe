package contentruntime

import (
	"errors"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// ErrQueryTooShort means the folded, trimmed query has fewer than minQueryRunes runes.
var ErrQueryTooShort = errors.New("search query too short")

const (
	minQueryRunes = 2
	maxResults    = 50
	snippetBefore = 60
	snippetAfter  = 100
)

// Search result kinds, in tie-break order.
const (
	KindLesson   = "lesson"
	KindLibrary  = "library"
	KindGlossary = "glossary"
	KindTimeline = "timeline"
	KindPrayer   = "prayer"
	KindSaint    = "saint"
	KindSin      = "sin"
)

var kindRank = map[string]int{KindLesson: 0, KindLibrary: 1, KindGlossary: 2, KindTimeline: 3, KindPrayer: 4, KindSaint: 5, KindSin: 6}

// SearchResult is one hit; Snippet is plain text in the original spelling.
type SearchResult struct {
	Kind, ID, Title, Snippet, Path string
}

// SearchResults holds at most maxResults hits and the total that matched.
type SearchResults struct {
	Results []SearchResult
	Total   int
}

// field is a searchable text: plain text and its foldKey (same rune count).
type field struct{ text, folded string }

func newField(markdown string) field {
	t := stripMarkdown(markdown)
	return field{t, foldKey(t)}
}

// searchDoc fields are ordered by rank: title, summary, body.
type searchDoc struct {
	kind, id, path string
	titleKey       string
	fields         [3]field
}

var (
	mdImage  = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	mdLink   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdTag    = regexp.MustCompile(`<[^>]+>`)
	mdMarks  = regexp.MustCompile("[*_`#>~]")
	mdList   = regexp.MustCompile(`(?m)^\s*(?:[-+]|\d+\.)\s+`)
	mdSpaces = regexp.MustCompile(`\s+`)
)

func stripMarkdown(markdown string) string {
	s := mdImage.ReplaceAllString(markdown, "$1")
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdTag.ReplaceAllString(s, " ")
	s = mdList.ReplaceAllString(s, "")
	s = mdMarks.ReplaceAllString(s, "")
	return strings.TrimSpace(mdSpaces.ReplaceAllString(s, " "))
}

// PlainText strips Markdown syntax, collapses whitespace and truncates to max
// runes (at a word boundary, with an ellipsis).
func PlainText(markdown string, max int) string {
	s := stripMarkdown(markdown)
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	cut := string(runes[:max-1])
	if runes[max-1] != ' ' {
		if i := strings.LastIndex(cut, " "); i > 0 {
			cut = cut[:i]
		}
	}
	return strings.TrimRight(cut, " ,;:.-") + "…"
}

// lessonPaths gives the full path of each lesson's first catalog position.
func lessonPaths(c Catalog) map[string]string {
	out := map[string]string{}
	for _, t := range c.Trails {
		for _, co := range t.Courses {
			for _, m := range co.Modules {
				for _, l := range m.Lessons {
					if _, ok := out[l.ID]; !ok {
						out[l.ID] = "/trilhas/" + t.ID + "/cursos/" + co.ID + "/modulos/" + m.ID + "/licoes/" + l.ID
					}
				}
			}
		}
	}
	return out
}

// LessonPaths returns a copy of the path of each catalog lesson.
func (r *Runtime) LessonPaths() map[string]string {
	src := r.content().lessonPaths
	out := make(map[string]string, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// buildIndex makes one document per searchable item. Lessons outside the
// catalog have no page, so they are not indexed.
func buildIndex(p *Package) []searchDoc {
	var docs []searchDoc
	add := func(kind, id, title, summary, body, path string) {
		docs = append(docs, searchDoc{kind: kind, id: id, path: path, titleKey: foldKey(title),
			fields: [3]field{newField(title), newField(summary), newField(body)}})
	}
	ids := make([]string, 0, len(p.lessons))
	for id := range p.lessons {
		ids = append(ids, id) // sorted: the index must be the same for the same package
	}
	sort.Strings(ids)
	for _, id := range ids {
		if path, ok := p.lessonPaths[id]; ok {
			add(KindLesson, id, p.lessons[id].Title, "", p.lessons[id].BodyMarkdown, path)
		}
	}
	for _, e := range p.library.entries {
		add(KindLibrary, e.ID, e.Title, e.Summary, e.BodyMarkdown, pagePath(KindLibrary, e.ID))
	}
	for _, t := range p.glossary {
		add(KindGlossary, t.ID, t.Term, "", t.DefinitionMarkdown, pagePath(KindGlossary, t.ID))
	}
	for _, e := range p.timeline.events {
		add(KindTimeline, e.ID, e.Title, e.Summary, e.BodyMarkdown, pagePath(KindTimeline, e.ID))
	}
	for _, e := range p.prayers.list {
		add(KindPrayer, e.ID, e.Title, e.Summary, e.BodyMarkdown, pagePath(KindPrayer, e.ID))
	}
	for _, e := range p.saints.list {
		add(KindSaint, e.ID, e.Title, e.Summary, e.BodyMarkdown, pagePath(KindSaint, e.ID))
	}
	// Not in pagePath: a capital sin is not a target of relacionados.
	for _, e := range p.sins.list {
		add(KindSin, e.ID, e.Title, e.Summary, e.BodyMarkdown, "/pecados-capitais/"+e.ID)
	}
	return docs
}

// Search finds items whose title, summary or body contains q, ignoring case
// and accents, ordered by best field, kind, folded title and id.
func (r *Runtime) Search(q string) (SearchResults, error) {
	needle := foldKey(strings.TrimSpace(q))
	if utf8.RuneCountInString(needle) < minQueryRunes {
		return SearchResults{}, ErrQueryTooShort
	}
	type hit struct {
		doc  *searchDoc
		best int
	}
	index := r.content().index
	var hits []hit
	for i := range index {
		for f := range index[i].fields {
			if strings.Contains(index[i].fields[f].folded, needle) {
				hits = append(hits, hit{&index[i], f})
				break
			}
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.best != b.best {
			return a.best < b.best
		}
		if ka, kb := kindRank[a.doc.kind], kindRank[b.doc.kind]; ka != kb {
			return ka < kb
		}
		if a.doc.titleKey != b.doc.titleKey {
			return a.doc.titleKey < b.doc.titleKey
		}
		return a.doc.id < b.doc.id
	})
	out := SearchResults{Total: len(hits), Results: []SearchResult{}}
	for _, h := range hits[:min(len(hits), maxResults)] {
		out.Results = append(out.Results, SearchResult{
			Kind: h.doc.kind, ID: h.doc.id, Title: h.doc.fields[0].text,
			Snippet: h.doc.snippet(needle), Path: h.doc.path,
		})
	}
	return out, nil
}

// snippet cuts the original text around the first match in summary or body;
// a title-only match shows the start of the summary (or body).
func (d *searchDoc) snippet(needle string) string {
	for _, f := range d.fields[1:] {
		if i := strings.Index(f.folded, needle); i >= 0 {
			// foldKey maps rune to rune, so rune offsets hold in both texts.
			return cutAround(f.text, utf8.RuneCountInString(f.folded[:i]), utf8.RuneCountInString(needle))
		}
	}
	for _, f := range d.fields[1:] {
		if f.text != "" {
			return cutAround(f.text, 0, 0)
		}
	}
	return d.fields[0].text
}

func cutAround(text string, off, n int) string {
	runes := []rune(text)
	start, end := max(0, off-snippetBefore), min(len(runes), off+n+snippetAfter)
	s := string(runes[start:end])
	if start > 0 {
		s = "…" + s
	}
	if end < len(runes) {
		s += "…"
	}
	return s
}
