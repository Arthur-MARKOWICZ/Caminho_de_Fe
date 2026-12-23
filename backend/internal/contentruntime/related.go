package contentruntime

import (
	"fmt"
	"strings"
)

// Related is a link from a lesson, library entry, timeline event or prayer to
// a glossary term, library entry, timeline event or prayer. Title and Path are filled
// by resolveRelated once the whole package is loaded.
type Related struct {
	Kind, ID, Title, Path string
}

// pagePath is the web path of a glossary, library, timeline, prayer or saint item.
func pagePath(kind, id string) string {
	switch kind {
	case KindGlossary:
		return "/glossario/" + id
	case KindLibrary:
		return "/biblioteca/" + id
	case KindTimeline:
		return "/linha-do-tempo/" + id
	case KindPrayer:
		return "/oracoes/" + id
	case KindSaint:
		return "/santos/" + id
	}
	return ""
}

// parseRelated checks the form of each "kind:id" item: shape, allowed kind
// and repetition. Existence is checked later by resolveRelated.
func parseRelated(raw []string) ([]Related, error) {
	out := make([]Related, 0, len(raw))
	seen := map[string]bool{}
	for _, s := range raw {
		kind, id, ok := strings.Cut(strings.TrimSpace(s), ":")
		if !ok || kind == "" || id == "" || strings.Contains(id, ":") {
			return nil, fmt.Errorf("relacionados %q is not in the kind:id form", s)
		}
		if pagePath(kind, id) == "" {
			return nil, fmt.Errorf("relacionados %q has invalid kind %q (want glossary, library, timeline, prayer or saint)", s, kind)
		}
		if seen[kind+":"+id] {
			return nil, fmt.Errorf("relacionados %q is duplicate in the same file", s)
		}
		seen[kind+":"+id] = true
		out = append(out, Related{Kind: kind, ID: id})
	}
	return out, nil
}

// resolveRelated fills title and path of every related item and fails on a
// target that is not in the package. It runs after all loaders.
func resolveRelated(p *Package) error {
	titles := map[string]string{}
	for _, t := range p.glossary {
		titles[KindGlossary+":"+t.ID] = t.Term
	}
	for _, e := range p.library.entries {
		titles[KindLibrary+":"+e.ID] = e.Title
	}
	for _, e := range p.timeline.events {
		titles[KindTimeline+":"+e.ID] = e.Title
	}
	for _, e := range p.prayers.list {
		titles[KindPrayer+":"+e.ID] = e.Title
	}
	for _, e := range p.saints.list {
		titles[KindSaint+":"+e.ID] = e.Title
	}
	resolve := func(file string, refs []Related) ([]Related, error) {
		out := make([]Related, len(refs))
		for i, r := range refs {
			title, ok := titles[r.Kind+":"+r.ID]
			if !ok {
				return nil, fmt.Errorf("%s relacionados %q not in package", file, r.Kind+":"+r.ID)
			}
			out[i] = Related{r.Kind, r.ID, title, pagePath(r.Kind, r.ID)}
		}
		return out, nil
	}
	var err error
	for id, l := range p.lessons {
		if l.Related, err = resolve("lessons/"+id+".md", l.Related); err != nil {
			return err
		}
		p.lessons[id] = l
	}
	for i, e := range p.library.entries {
		if e.Related, err = resolve(e.file, e.Related); err != nil {
			return err
		}
		p.library.entries[i] = e
		p.library.byID[e.ID] = e
	}
	for i, e := range p.timeline.events {
		if e.Related, err = resolve("timeline/"+e.ID+".md", e.Related); err != nil {
			return err
		}
		p.timeline.events[i] = e
		p.timeline.byID[e.ID] = e
	}
	for i, e := range p.prayers.list {
		if e.Related, err = resolve("prayers/"+e.ID+".md", e.Related); err != nil {
			return err
		}
		p.prayers.list[i] = e
		p.prayers.byID[e.ID] = e
	}
	for i, e := range p.saints.list {
		if e.Related, err = resolve("saints/"+e.ID+".md", e.Related); err != nil {
			return err
		}
		p.saints.list[i] = e
		p.saints.byID[e.ID] = e
	}
	for i, e := range p.virtues.list {
		if e.Related, err = resolve("virtues/"+e.ID+".md", e.Related); err != nil {
			return err
		}
		p.virtues.list[i] = e
		p.virtues.byID[e.ID] = e
	}
	for i, e := range p.sins.list {
		if e.Related, err = resolve("sins/"+e.ID+".md", e.Related); err != nil {
			return err
		}
		p.sins.list[i] = e
		p.sins.byID[e.ID] = e
	}
	return nil
}
