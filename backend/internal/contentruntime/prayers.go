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

var ErrInvalidPrayer = errors.New("invalid prayer")
var ErrPrayerNotFound = errors.New("prayer not found")

// PrayerSummary is a prayer without its text, origin or Latin text.
type PrayerSummary struct {
	ID      string
	Title   string
	Summary string
	// Nature is the prayer's editorial nature (Editorial.Nature).
	Nature string
}

// Prayer is a traditional prayer: study material outside trails. Origin
// (Markdown) and Latin are empty when the prayer does not declare them.
type Prayer struct {
	PrayerSummary
	BodyMarkdown   string
	OriginMarkdown string
	Latin          string
	Editorial      Editorial
	Related        []Related
}

type prayers struct {
	list []Prayer // alphabetical
	byID map[string]Prayer
}

type prayerFrontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string   `yaml:"id"`
	Title                string   `yaml:"title"`
	Resumo               string   `yaml:"resumo"`
	Origem               string   `yaml:"origem"`
	Latim                string   `yaml:"latim"`
	Relacionados         []string `yaml:"relacionados"`
}

// loadPrayers reads content/prayers/*.md (optional directory) and returns
// the prayers ordered by title, ignoring accents and case.
func loadPrayers(fsys fs.FS) (prayers, error) {
	dir := "prayers"
	out := prayers{list: []Prayer{}, byID: map[string]Prayer{}}
	if _, err := fs.Stat(fsys, dir); errors.Is(err, fs.ErrNotExist) {
		return out, nil
	} else if err != nil {
		return prayers{}, fmt.Errorf("%w: stat %s: %v", ErrInvalidPrayer, dir, err)
	}

	files, err := fs.Glob(fsys, path.Join(dir, "*.md"))
	if err != nil {
		return prayers{}, fmt.Errorf("%w: list %s: %v", ErrInvalidPrayer, dir, err)
	}
	sort.Strings(files)

	for _, file := range files {
		p, err := parsePrayerFile(fsys, file)
		if err != nil {
			return prayers{}, fmt.Errorf("%w: %s: %w", ErrInvalidPrayer, file, err)
		}
		out.byID[p.ID] = p
		out.list = append(out.list, p)
	}
	sort.SliceStable(out.list, func(i, j int) bool {
		return lessFolded(out.list[i].Title, out.list[i].ID, out.list[j].Title, out.list[j].ID)
	})
	return out, nil
}

func parsePrayerFile(fsys fs.FS, file string) (Prayer, error) {
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return Prayer{}, err
	}
	fm, body, err := splitFrontmatter(raw)
	if err != nil {
		return Prayer{}, err
	}
	var meta prayerFrontmatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return Prayer{}, fmt.Errorf("frontmatter: %w", err)
	}

	switch {
	case meta.ID == "":
		return Prayer{}, errors.New("frontmatter id is empty")
	case meta.Title == "":
		return Prayer{}, errors.New("frontmatter title is empty")
	case strings.TrimSpace(meta.Resumo) == "":
		return Prayer{}, errors.New("frontmatter resumo is empty")
	case body == "":
		return Prayer{}, errors.New("markdown body is empty")
	}
	if name := strings.TrimSuffix(path.Base(file), ".md"); name != meta.ID {
		return Prayer{}, fmt.Errorf("file name %q differs from id %q", name, meta.ID)
	}
	editorial, err := parseEditorial(meta.editorialFrontmatter)
	if err != nil {
		return Prayer{}, err
	}
	related, err := parseRelated(meta.Relacionados)
	if err != nil {
		return Prayer{}, err
	}

	return Prayer{
		PrayerSummary: PrayerSummary{
			ID:      meta.ID,
			Title:   meta.Title,
			Summary: strings.TrimSpace(meta.Resumo),
			Nature:  editorial.Nature,
		},
		BodyMarkdown:   body,
		OriginMarkdown: strings.TrimSpace(meta.Origem),
		Latin:          strings.TrimSpace(meta.Latim),
		Editorial:      editorial,
		Related:        related,
	}, nil
}

// ListPrayers returns the prayer summaries, alphabetical, without texts.
func (r *Runtime) ListPrayers() []PrayerSummary {
	list := r.content().prayers.list
	out := make([]PrayerSummary, 0, len(list))
	for _, p := range list {
		out = append(out, p.PrayerSummary)
	}
	return out
}

// GetPrayer returns one prayer in full.
func (r *Runtime) GetPrayer(id string) (Prayer, error) {
	p, ok := r.content().prayers.byID[id]
	if !ok {
		return Prayer{}, fmt.Errorf("prayer %s: %w", id, ErrPrayerNotFound)
	}
	return p, nil
}
