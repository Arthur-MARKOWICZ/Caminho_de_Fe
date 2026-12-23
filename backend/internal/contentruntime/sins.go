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

var ErrInvalidSin = errors.New("invalid sin")
var ErrSinNotFound = errors.New("sin not found")

// SinSummary is a capital sin without its explanation and suggestions.
type SinSummary struct {
	ID      string
	Title   string
	Summary string
	// Nature is the editorial nature (Editorial.Nature).
	Nature string
}

// SinVirtue is the virtue opposed to a capital sin.
type SinVirtue struct {
	Name  string
	About string
}

// Sin is one capital sin. BodyMarkdown and Temptation are teaching; DailyLife,
// Steps and Examination are practical suggestions.
type Sin struct {
	SinSummary
	Temptation   string
	Virtue       SinVirtue
	DailyLife    []string
	Steps        []string
	Examination  []string
	BodyMarkdown string
	Editorial    Editorial
	Related      []Related
	order        int
}

type sins struct {
	list []Sin // traditional order (ordem)
	byID map[string]Sin
}

type sinFrontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string `yaml:"id"`
	Title                string `yaml:"title"`
	Ordem                int    `yaml:"ordem"`
	Resumo               string `yaml:"resumo"`
	Tentacao             string `yaml:"tentacao"`
	Virtude              struct {
		Nome  string `yaml:"nome"`
		Sobre string `yaml:"sobre"`
	} `yaml:"virtude"`
	Cotidiano    []string `yaml:"cotidiano"`
	Passos       []string `yaml:"passos"`
	Exame        []string `yaml:"exame"`
	Relacionados []string `yaml:"relacionados"`
}

// loadSins reads content/sins/*.md (optional directory) and returns the
// capital sins ordered by ordem, which must not repeat.
func loadSins(fsys fs.FS) (sins, error) {
	dir := "sins"
	out := sins{list: []Sin{}, byID: map[string]Sin{}}
	if _, err := fs.Stat(fsys, dir); errors.Is(err, fs.ErrNotExist) {
		return out, nil
	} else if err != nil {
		return sins{}, fmt.Errorf("%w: stat %s: %v", ErrInvalidSin, dir, err)
	}

	files, err := fs.Glob(fsys, path.Join(dir, "*.md"))
	if err != nil {
		return sins{}, fmt.Errorf("%w: list %s: %v", ErrInvalidSin, dir, err)
	}
	sort.Strings(files)

	orders := map[int]string{}
	for _, file := range files {
		s, err := parseSinFile(fsys, file)
		if err != nil {
			return sins{}, fmt.Errorf("%w: %s: %w", ErrInvalidSin, file, err)
		}
		if prev, dup := orders[s.order]; dup {
			return sins{}, fmt.Errorf("%w: %s: frontmatter ordem %d repeated in %s", ErrInvalidSin, file, s.order, prev)
		}
		orders[s.order] = file
		out.list = append(out.list, s)
		out.byID[s.ID] = s
	}
	sort.Slice(out.list, func(i, j int) bool { return out.list[i].order < out.list[j].order })
	return out, nil
}

func parseSinFile(fsys fs.FS, file string) (Sin, error) {
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return Sin{}, err
	}
	fm, body, err := splitFrontmatter(raw)
	if err != nil {
		return Sin{}, err
	}
	var meta sinFrontmatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return Sin{}, fmt.Errorf("frontmatter: %w", err)
	}

	s := Sin{
		SinSummary:   SinSummary{ID: meta.ID, Title: meta.Title, Summary: strings.TrimSpace(meta.Resumo)},
		Temptation:   strings.TrimSpace(meta.Tentacao),
		Virtue:       SinVirtue{Name: strings.TrimSpace(meta.Virtude.Nome), About: strings.TrimSpace(meta.Virtude.Sobre)},
		DailyLife:    nonBlank(meta.Cotidiano),
		Steps:        nonBlank(meta.Passos),
		Examination:  nonBlank(meta.Exame),
		BodyMarkdown: body,
		order:        meta.Ordem,
	}
	switch {
	case s.ID == "":
		return Sin{}, errors.New("frontmatter id is empty")
	case s.Title == "":
		return Sin{}, errors.New("frontmatter title is empty")
	case s.order <= 0:
		return Sin{}, errors.New("frontmatter ordem is required and must be a positive number")
	case s.Summary == "":
		return Sin{}, errors.New("frontmatter resumo is empty")
	case s.Temptation == "":
		return Sin{}, errors.New("frontmatter tentacao is empty")
	case s.Virtue.Name == "":
		return Sin{}, errors.New("frontmatter virtude.nome is empty")
	case s.Virtue.About == "":
		return Sin{}, errors.New("frontmatter virtude.sobre is empty")
	case len(s.DailyLife) == 0:
		return Sin{}, errors.New("frontmatter cotidiano is empty")
	case len(s.Steps) == 0:
		return Sin{}, errors.New("frontmatter passos is empty")
	case len(s.Examination) == 0:
		return Sin{}, errors.New("frontmatter exame is empty")
	case body == "":
		return Sin{}, errors.New("markdown body is empty")
	}
	if name := strings.TrimSuffix(path.Base(file), ".md"); name != s.ID {
		return Sin{}, fmt.Errorf("file name %q differs from id %q", name, s.ID)
	}

	if s.Editorial, err = parseEditorial(meta.editorialFrontmatter); err != nil {
		return Sin{}, err
	}
	s.Nature = s.Editorial.Nature
	if s.Related, err = parseRelated(meta.Relacionados); err != nil {
		return Sin{}, err
	}
	return s, nil
}

// nonBlank trims the items and drops the empty ones.
func nonBlank(items []string) []string {
	out := []string{}
	for _, v := range items {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// ListSins returns the capital sin summaries in the traditional order.
func (r *Runtime) ListSins() []SinSummary {
	list := r.content().sins.list
	out := make([]SinSummary, 0, len(list))
	for _, s := range list {
		out = append(out, s.SinSummary)
	}
	return out
}

// GetSin returns one capital sin in full.
func (r *Runtime) GetSin(id string) (Sin, error) {
	s, ok := r.content().sins.byID[id]
	if !ok {
		return Sin{}, fmt.Errorf("sin %s: %w", id, ErrSinNotFound)
	}
	return s, nil
}
