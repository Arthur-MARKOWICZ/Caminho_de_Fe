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

var ErrInvalidDevotion = errors.New("invalid devotion")
var ErrDevotionNotFound = errors.New("devotion not found")

// DevotionSummary is a devotion without body, steps or groups.
type DevotionSummary struct {
	ID      string
	Title   string
	Summary string
	// Nature is the devotion's editorial nature (Editorial.Nature).
	Nature string
}

// DevotionPrayer is a prayer taken from the prayers kind.
type DevotionPrayer struct {
	ID           string
	Title        string
	BodyMarkdown string
}

// DevotionStep carries a prayer (repeated Times) or an instruction, never both.
type DevotionStep struct {
	Prayer      *DevotionPrayer
	Times       int
	Instruction string
}

// Mystery is cited by title and Bible reference; never the passage.
type Mystery struct {
	Title     string
	Reference string
}

// MysteryGroup is a set of mysteries tied to weekdays (0 Sunday to 6 Saturday).
type MysteryGroup struct {
	ID        string
	Name      string
	Weekdays  []int
	Mysteries []Mystery
}

// Devotion is a form of prayer described as data: study material outside trails.
type Devotion struct {
	DevotionSummary
	BodyMarkdown string
	Opening      []DevotionStep
	Decade       []DevotionStep
	Closing      []DevotionStep
	Groups       []MysteryGroup
	Editorial    Editorial
}

type devotions struct {
	list []Devotion // alphabetical
	byID map[string]Devotion
}

type devotionStepFrontmatter struct {
	Oracao    string `yaml:"oracao"`
	Vezes     int    `yaml:"vezes"`
	Instrucao string `yaml:"instrucao"`
}

type devotionGroupFrontmatter struct {
	ID        string `yaml:"id"`
	Nome      string `yaml:"nome"`
	Dias      []int  `yaml:"dias"`
	Misterios []struct {
		Titulo     string `yaml:"titulo"`
		Referencia string `yaml:"referencia"`
	} `yaml:"misterios"`
}

type devotionFrontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string                     `yaml:"id"`
	Title                string                     `yaml:"title"`
	Resumo               string                     `yaml:"resumo"`
	Abertura             []devotionStepFrontmatter  `yaml:"abertura"`
	Dezena               []devotionStepFrontmatter  `yaml:"dezena"`
	Encerramento         []devotionStepFrontmatter  `yaml:"encerramento"`
	Grupos               []devotionGroupFrontmatter `yaml:"grupos"`
}

// loadDevotions reads content/devotions/*.md (optional directory), resolves
// each prayer step against ps and orders the devotions by title, ignoring
// accents and case.
func loadDevotions(fsys fs.FS, ps prayers) (devotions, error) {
	dir := "devotions"
	out := devotions{list: []Devotion{}, byID: map[string]Devotion{}}
	if _, err := fs.Stat(fsys, dir); errors.Is(err, fs.ErrNotExist) {
		return out, nil
	} else if err != nil {
		return devotions{}, fmt.Errorf("%w: stat %s: %v", ErrInvalidDevotion, dir, err)
	}

	files, err := fs.Glob(fsys, path.Join(dir, "*.md"))
	if err != nil {
		return devotions{}, fmt.Errorf("%w: list %s: %v", ErrInvalidDevotion, dir, err)
	}
	sort.Strings(files)

	for _, file := range files {
		d, err := parseDevotionFile(fsys, file)
		if err == nil {
			err = resolveDevotionPrayers(&d, ps)
		}
		if err != nil {
			return devotions{}, fmt.Errorf("%w: %s: %w", ErrInvalidDevotion, file, err)
		}
		out.byID[d.ID] = d
		out.list = append(out.list, d)
	}
	sort.SliceStable(out.list, func(i, j int) bool {
		return lessFolded(out.list[i].Title, out.list[i].ID, out.list[j].Title, out.list[j].ID)
	})
	return out, nil
}

// parseDevotionFile reads one devotion alone: prayer steps keep only their
// identifier until resolveDevotionPrayers runs.
func parseDevotionFile(fsys fs.FS, file string) (Devotion, error) {
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return Devotion{}, err
	}
	fm, body, err := splitFrontmatter(raw)
	if err != nil {
		return Devotion{}, err
	}
	var meta devotionFrontmatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return Devotion{}, fmt.Errorf("frontmatter: %w", err)
	}

	switch {
	case meta.ID == "":
		return Devotion{}, errors.New("frontmatter id is empty")
	case meta.Title == "":
		return Devotion{}, errors.New("frontmatter title is empty")
	case strings.TrimSpace(meta.Resumo) == "":
		return Devotion{}, errors.New("frontmatter resumo is empty")
	case body == "":
		return Devotion{}, errors.New("markdown body is empty")
	}
	if name := strings.TrimSuffix(path.Base(file), ".md"); name != meta.ID {
		return Devotion{}, fmt.Errorf("file name %q differs from id %q", name, meta.ID)
	}
	if len(meta.Grupos) > 0 && len(meta.Dezena) == 0 {
		return Devotion{}, errors.New("frontmatter dezena is empty but grupos is declared")
	}

	d := Devotion{BodyMarkdown: body, Groups: []MysteryGroup{}}
	if d.Opening, err = parseDevotionSteps("abertura", meta.Abertura); err != nil {
		return Devotion{}, err
	}
	if d.Decade, err = parseDevotionSteps("dezena", meta.Dezena); err != nil {
		return Devotion{}, err
	}
	if d.Closing, err = parseDevotionSteps("encerramento", meta.Encerramento); err != nil {
		return Devotion{}, err
	}
	if d.Groups, err = parseMysteryGroups(meta.Grupos); err != nil {
		return Devotion{}, err
	}

	editorial, err := parseEditorial(meta.editorialFrontmatter)
	if err != nil {
		return Devotion{}, err
	}
	d.DevotionSummary = DevotionSummary{ID: meta.ID, Title: meta.Title, Summary: strings.TrimSpace(meta.Resumo), Nature: editorial.Nature}
	d.Editorial = editorial
	return d, nil
}

func parseDevotionSteps(field string, in []devotionStepFrontmatter) ([]DevotionStep, error) {
	out := make([]DevotionStep, 0, len(in))
	for i, s := range in {
		prayer, instr := strings.TrimSpace(s.Oracao), strings.TrimSpace(s.Instrucao)
		switch {
		case (prayer == "") == (instr == ""):
			return nil, fmt.Errorf("frontmatter %s[%d] needs exactly one of oracao and instrucao", field, i)
		case s.Vezes < 0 || (instr != "" && s.Vezes != 0):
			return nil, fmt.Errorf("frontmatter %s[%d] has an invalid vezes", field, i)
		}
		step := DevotionStep{Times: 1, Instruction: instr}
		if prayer != "" {
			step.Prayer = &DevotionPrayer{ID: prayer}
			if s.Vezes > 0 {
				step.Times = s.Vezes
			}
		}
		out = append(out, step)
	}
	return out, nil
}

func parseMysteryGroups(in []devotionGroupFrontmatter) ([]MysteryGroup, error) {
	out := make([]MysteryGroup, 0, len(in))
	ids := map[string]bool{}
	dayOwner := map[int]string{}
	for i, g := range in {
		id, name := strings.TrimSpace(g.ID), strings.TrimSpace(g.Nome)
		if id == "" || name == "" {
			return nil, fmt.Errorf("frontmatter grupos[%d] needs id and nome", i)
		}
		if ids[id] {
			return nil, fmt.Errorf("frontmatter grupos id %q repeated", id)
		}
		ids[id] = true
		for _, day := range g.Dias {
			if day < 0 || day > 6 {
				return nil, fmt.Errorf("frontmatter grupos[%d] dias has %d, want 0 to 6", i, day)
			}
			if other, taken := dayOwner[day]; taken {
				return nil, fmt.Errorf("frontmatter grupos: weekday %d is in %q and %q", day, other, id)
			}
			dayOwner[day] = id
		}
		group := MysteryGroup{ID: id, Name: name, Weekdays: append([]int{}, g.Dias...), Mysteries: []Mystery{}}
		for j, m := range g.Misterios {
			title, ref := strings.TrimSpace(m.Titulo), strings.TrimSpace(m.Referencia)
			if title == "" || ref == "" {
				return nil, fmt.Errorf("frontmatter grupos[%d] misterios[%d] needs titulo and referencia", i, j)
			}
			group.Mysteries = append(group.Mysteries, Mystery{Title: title, Reference: ref})
		}
		out = append(out, group)
	}
	return out, nil
}

// resolveDevotionPrayers fills each prayer step with the prayer's title and
// text; an unknown prayer is an error.
func resolveDevotionPrayers(d *Devotion, ps prayers) error {
	for _, list := range []struct {
		field string
		steps []DevotionStep
	}{{"abertura", d.Opening}, {"dezena", d.Decade}, {"encerramento", d.Closing}} {
		for i, step := range list.steps {
			if step.Prayer == nil {
				continue
			}
			p, ok := ps.byID[step.Prayer.ID]
			if !ok {
				return fmt.Errorf("frontmatter %s[%d]: prayer %q not in package", list.field, i, step.Prayer.ID)
			}
			list.steps[i].Prayer = &DevotionPrayer{ID: p.ID, Title: p.Title, BodyMarkdown: p.BodyMarkdown}
		}
	}
	return nil
}

// ListDevotions returns the devotion summaries, alphabetical.
func (r *Runtime) ListDevotions() []DevotionSummary {
	list := r.content().devotions.list
	out := make([]DevotionSummary, 0, len(list))
	for _, d := range list {
		out = append(out, d.DevotionSummary)
	}
	return out
}

// GetDevotion returns one devotion in full, prayers resolved.
func (r *Runtime) GetDevotion(id string) (Devotion, error) {
	d, ok := r.content().devotions.byID[id]
	if !ok {
		return Devotion{}, fmt.Errorf("devotion %s: %w", id, ErrDevotionNotFound)
	}
	return d, nil
}
