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

var ErrInvalidVirtue = errors.New("invalid virtue")
var ErrVirtueNotFound = errors.New("virtue not found")

// VirtueSummary is a virtue without teaching or practical fields.
type VirtueSummary struct {
	ID      string
	Title   string
	Summary string
	Group   string // cardeal or teologal
	// Nature is the virtue's editorial nature (Editorial.Nature).
	Nature string
}

// VirtuePractice is a suggestion for living the virtue in one area of life.
type VirtuePractice struct {
	Area    string `yaml:"area"`
	Example string `yaml:"exemplo"`
}

// VirtueOpposites is what opposes a virtue; Excess is empty when not declared.
type VirtueOpposites struct {
	Lack   string `yaml:"falta"`
	Excess string `yaml:"excesso"`
}

// Virtue is study material outside trails. BodyMarkdown is what the Church
// teaches; the other fields are practical suggestions.
type Virtue struct {
	VirtueSummary
	BodyMarkdown string
	Practices    []VirtuePractice
	Opposites    *VirtueOpposites
	Purpose      string
	Examination  []string
	Editorial    Editorial
	Related      []Related
	order        int
}

type virtues struct {
	list []Virtue // by ordem, then title
	byID map[string]Virtue
}

type virtueFrontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string           `yaml:"id"`
	Title                string           `yaml:"title"`
	Resumo               string           `yaml:"resumo"`
	Grupo                string           `yaml:"grupo"`
	Ordem                int              `yaml:"ordem"`
	Praticas             []VirtuePractice `yaml:"praticas"`
	Opostos              *VirtueOpposites `yaml:"opostos"`
	Proposito            string           `yaml:"proposito"`
	Exame                []string         `yaml:"exame"`
	Relacionados         []string         `yaml:"relacionados"`
}

// loadVirtues reads content/virtues/*.md (optional directory). A repeated id
// is impossible to load: the file name must equal the id.
func loadVirtues(fsys fs.FS) (virtues, error) {
	out := virtues{list: []Virtue{}, byID: map[string]Virtue{}}
	files, err := fs.Glob(fsys, "virtues/*.md")
	if err != nil {
		return virtues{}, fmt.Errorf("%w: list virtues: %v", ErrInvalidVirtue, err)
	}
	for _, file := range files {
		v, err := parseVirtueFile(fsys, file)
		if err != nil {
			return virtues{}, fmt.Errorf("%w: %s: %w", ErrInvalidVirtue, file, err)
		}
		out.byID[v.ID] = v
		out.list = append(out.list, v)
	}
	sort.SliceStable(out.list, func(i, j int) bool {
		a, b := out.list[i], out.list[j]
		if a.order != b.order {
			return a.order < b.order
		}
		return lessFolded(a.Title, a.ID, b.Title, b.ID)
	})
	return out, nil
}

func parseVirtueFile(fsys fs.FS, file string) (Virtue, error) {
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return Virtue{}, err
	}
	fm, body, err := splitFrontmatter(raw)
	if err != nil {
		return Virtue{}, err
	}
	var meta virtueFrontmatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return Virtue{}, fmt.Errorf("frontmatter: %w", err)
	}

	switch {
	case meta.ID == "":
		return Virtue{}, errors.New("frontmatter id is empty")
	case strings.TrimSpace(meta.Title) == "":
		return Virtue{}, errors.New("frontmatter title is empty")
	case strings.TrimSpace(meta.Resumo) == "":
		return Virtue{}, errors.New("frontmatter resumo is empty")
	case meta.Grupo != "cardeal" && meta.Grupo != "teologal":
		return Virtue{}, fmt.Errorf("frontmatter grupo %q must be cardeal or teologal", meta.Grupo)
	case meta.Ordem < 1:
		return Virtue{}, errors.New("frontmatter ordem must be 1 or more")
	case len(meta.Praticas) == 0:
		return Virtue{}, errors.New("frontmatter praticas is empty")
	case strings.TrimSpace(meta.Proposito) == "":
		return Virtue{}, errors.New("frontmatter proposito is empty")
	case len(meta.Exame) == 0:
		return Virtue{}, errors.New("frontmatter exame is empty")
	case body == "":
		return Virtue{}, errors.New("markdown body is empty")
	}
	if name := strings.TrimSuffix(path.Base(file), ".md"); name != meta.ID {
		return Virtue{}, fmt.Errorf("file name %q differs from id %q", name, meta.ID)
	}
	for i, p := range meta.Praticas {
		p.Area, p.Example = strings.TrimSpace(p.Area), strings.TrimSpace(p.Example)
		if p.Area == "" || p.Example == "" {
			return Virtue{}, fmt.Errorf("frontmatter praticas[%d] needs area and exemplo", i)
		}
		meta.Praticas[i] = p
	}
	for i, q := range meta.Exame {
		if meta.Exame[i] = strings.TrimSpace(q); meta.Exame[i] == "" {
			return Virtue{}, fmt.Errorf("frontmatter exame[%d] is empty", i)
		}
	}
	opposites := meta.Opostos
	if opposites != nil {
		opposites.Lack, opposites.Excess = strings.TrimSpace(opposites.Lack), strings.TrimSpace(opposites.Excess)
		if opposites.Lack == "" {
			return Virtue{}, errors.New("frontmatter opostos needs falta")
		}
	}

	editorial, err := parseEditorial(meta.editorialFrontmatter)
	if err != nil {
		return Virtue{}, err
	}
	related, err := parseRelated(meta.Relacionados)
	if err != nil {
		return Virtue{}, err
	}

	return Virtue{
		VirtueSummary: VirtueSummary{
			ID:      meta.ID,
			Title:   strings.TrimSpace(meta.Title),
			Summary: strings.TrimSpace(meta.Resumo),
			Group:   meta.Grupo,
			Nature:  editorial.Nature,
		},
		BodyMarkdown: body,
		Practices:    meta.Praticas,
		Opposites:    opposites,
		Purpose:      strings.TrimSpace(meta.Proposito),
		Examination:  meta.Exame,
		Editorial:    editorial,
		Related:      related,
		order:        meta.Ordem,
	}, nil
}

// ListVirtues returns the virtue summaries, by ordem then title.
func (r *Runtime) ListVirtues() []VirtueSummary {
	list := r.content().virtues.list
	out := make([]VirtueSummary, 0, len(list))
	for _, v := range list {
		out = append(out, v.VirtueSummary)
	}
	return out
}

// GetVirtue returns one virtue in full.
func (r *Runtime) GetVirtue(id string) (Virtue, error) {
	v, ok := r.content().virtues.byID[id]
	if !ok {
		return Virtue{}, fmt.Errorf("virtue %s: %w", id, ErrVirtueNotFound)
	}
	return v, nil
}
