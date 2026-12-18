package contentruntime

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var ErrInvalidSaint = errors.New("invalid saint")
var ErrSaintNotFound = errors.New("saint not found")

// SaintSummary is a saint without life, tradition, works or prayer.
type SaintSummary struct {
	ID      string
	Title   string
	Summary string
	// Nature is the saint's editorial nature (Editorial.Nature).
	Nature string
}

// SaintWork is a work cited by title with what it is about; never its text.
type SaintWork struct {
	Title string
	About string
}

// SaintPrayer is the prayer tied to a saint, cited by name with what it is.
type SaintPrayer struct {
	Name  string
	About string
}

// Saint is a well-known saint: study material outside trails. Epoch and
// Tradition are empty and Prayer is nil when the saint does not declare them.
type Saint struct {
	SaintSummary
	KnownFor     string
	BodyMarkdown string
	Epoch        string
	Tradition    string
	Patronage    []string
	Works        []SaintWork
	Prayer       *SaintPrayer
	Editorial    Editorial
	Related      []Related
}

type saints struct {
	list []Saint // alphabetical
	byID map[string]Saint
}

type saintPairFrontmatter struct {
	Titulo string `yaml:"titulo"`
	Nome   string `yaml:"nome"`
	Sobre  string `yaml:"sobre"`
}

type saintFrontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string                 `yaml:"id"`
	Title                string                 `yaml:"title"`
	Resumo               string                 `yaml:"resumo"`
	ConhecidoPor         string                 `yaml:"conhecidoPor"`
	Epoca                string                 `yaml:"epoca"`
	Patronato            []string               `yaml:"patronato"`
	Tradicao             string                 `yaml:"tradicao"`
	Obras                []saintPairFrontmatter `yaml:"obras"`
	Oracao               *saintPairFrontmatter  `yaml:"oracao"`
	Relacionados         []string               `yaml:"relacionados"`
}

// loadSaints reads content/saints/*.md (optional directory) and returns
// the saints ordered by title, ignoring accents and case.
func loadSaints(fsys fs.FS) (saints, error) {
	dir := "saints"
	out := saints{list: []Saint{}, byID: map[string]Saint{}}
	if _, err := fs.Stat(fsys, dir); errors.Is(err, fs.ErrNotExist) {
		return out, nil
	} else if err != nil {
		return saints{}, fmt.Errorf("%w: stat %s: %v", ErrInvalidSaint, dir, err)
	}

	files, err := fs.Glob(fsys, path.Join(dir, "*.md"))
	if err != nil {
		return saints{}, fmt.Errorf("%w: list %s: %v", ErrInvalidSaint, dir, err)
	}
	sort.Strings(files)

	for _, file := range files {
		s, err := parseSaintFile(fsys, file)
		if err != nil {
			return saints{}, fmt.Errorf("%w: %s: %w", ErrInvalidSaint, file, err)
		}
		out.byID[s.ID] = s
		out.list = append(out.list, s)
	}
	sort.SliceStable(out.list, func(i, j int) bool {
		return lessFolded(out.list[i].Title, out.list[i].ID, out.list[j].Title, out.list[j].ID)
	})
	return out, nil
}

func parseSaintFile(fsys fs.FS, file string) (Saint, error) {
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return Saint{}, err
	}
	fm, body, err := splitFrontmatter(raw)
	if err != nil {
		return Saint{}, err
	}
	var meta saintFrontmatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return Saint{}, fmt.Errorf("frontmatter: %w", err)
	}

	switch {
	case meta.ID == "":
		return Saint{}, errors.New("frontmatter id is empty")
	case meta.Title == "":
		return Saint{}, errors.New("frontmatter title is empty")
	case strings.TrimSpace(meta.Resumo) == "":
		return Saint{}, errors.New("frontmatter resumo is empty")
	case strings.TrimSpace(meta.ConhecidoPor) == "":
		return Saint{}, errors.New("frontmatter conhecidoPor is empty")
	case body == "":
		return Saint{}, errors.New("markdown body is empty")
	}
	if name := strings.TrimSuffix(path.Base(file), ".md"); name != meta.ID {
		return Saint{}, fmt.Errorf("file name %q differs from id %q", name, meta.ID)
	}

	works := []SaintWork{}
	for i, w := range meta.Obras {
		title, about := strings.TrimSpace(w.Titulo), strings.TrimSpace(w.Sobre)
		if title == "" || about == "" {
			return Saint{}, fmt.Errorf("frontmatter obras[%d] needs titulo and sobre", i)
		}
		works = append(works, SaintWork{Title: title, About: about})
	}
	var prayer *SaintPrayer
	if meta.Oracao != nil {
		name, about := strings.TrimSpace(meta.Oracao.Nome), strings.TrimSpace(meta.Oracao.Sobre)
		if name == "" || about == "" {
			return Saint{}, errors.New("frontmatter oracao needs nome and sobre")
		}
		prayer = &SaintPrayer{Name: name, About: about}
	}
	patronage := []string{}
	for _, p := range meta.Patronato {
		if p = strings.TrimSpace(p); p != "" {
			patronage = append(patronage, p)
		}
	}

	editorial, err := parseEditorial(meta.editorialFrontmatter)
	if err != nil {
		return Saint{}, err
	}
	related, err := parseRelated(meta.Relacionados)
	if err != nil {
		return Saint{}, err
	}

	return Saint{
		SaintSummary: SaintSummary{
			ID:      meta.ID,
			Title:   meta.Title,
			Summary: strings.TrimSpace(meta.Resumo),
			Nature:  editorial.Nature,
		},
		KnownFor:     strings.TrimSpace(meta.ConhecidoPor),
		BodyMarkdown: body,
		Epoch:        strings.TrimSpace(meta.Epoca),
		Tradition:    strings.TrimSpace(meta.Tradicao),
		Patronage:    patronage,
		Works:        works,
		Prayer:       prayer,
		Editorial:    editorial,
		Related:      related,
	}, nil
}

// ListSaints returns the saint summaries, alphabetical.
func (r *Runtime) ListSaints() []SaintSummary {
	list := r.content().saints.list
	out := make([]SaintSummary, 0, len(list))
	for _, s := range list {
		out = append(out, s.SaintSummary)
	}
	return out
}

// GetSaint returns one saint in full.
func (r *Runtime) GetSaint(id string) (Saint, error) {
	s, ok := r.content().saints.byID[id]
	if !ok {
		return Saint{}, fmt.Errorf("saint %s: %w", id, ErrSaintNotFound)
	}
	return s, nil
}
