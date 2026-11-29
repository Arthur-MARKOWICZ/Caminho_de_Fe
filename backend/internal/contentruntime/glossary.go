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

var ErrInvalidGlossary = errors.New("invalid glossary")

// GlossaryTerm is a term with its Markdown definition.
type GlossaryTerm struct {
	ID                 string
	Term               string
	DefinitionMarkdown string
	Editorial          Editorial
}

type glossaryFrontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string `yaml:"id"`
	Termo                string `yaml:"termo"`
}

// loadGlossary reads content/glossary/*.md (optional directory) and returns
// the terms ordered alphabetically, ignoring accents and letter case.
func loadGlossary(fsys fs.FS) ([]GlossaryTerm, error) {
	dir := "glossary"
	if _, err := fs.Stat(fsys, dir); errors.Is(err, fs.ErrNotExist) {
		return []GlossaryTerm{}, nil
	} else if err != nil {
		return nil, fmt.Errorf("%w: stat %s: %v", ErrInvalidGlossary, dir, err)
	}

	files, err := fs.Glob(fsys, path.Join(dir, "*.md"))
	if err != nil {
		return nil, fmt.Errorf("%w: list %s: %v", ErrInvalidGlossary, dir, err)
	}
	sort.Strings(files)

	terms := make([]GlossaryTerm, 0, len(files))
	pathByID := make(map[string]string, len(files))
	for _, file := range files {
		term, err := parseGlossaryFile(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalidGlossary, file, err)
		}
		if prev, dup := pathByID[term.ID]; dup {
			return nil, fmt.Errorf("%w: term id %q repeated in %s and %s", ErrInvalidGlossary, term.ID, prev, file)
		}
		pathByID[term.ID] = file
		terms = append(terms, term)
	}

	sort.SliceStable(terms, func(i, j int) bool {
		return lessFolded(terms[i].Term, terms[i].ID, terms[j].Term, terms[j].ID)
	})
	return terms, nil
}

func parseGlossaryFile(fsys fs.FS, file string) (GlossaryTerm, error) {
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return GlossaryTerm{}, err
	}
	fm, body, err := splitFrontmatter(raw)
	if err != nil {
		return GlossaryTerm{}, err
	}
	var meta glossaryFrontmatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return GlossaryTerm{}, fmt.Errorf("frontmatter: %w", err)
	}

	switch {
	case meta.ID == "":
		return GlossaryTerm{}, errors.New("frontmatter id is empty")
	case strings.TrimSpace(meta.Termo) == "":
		return GlossaryTerm{}, errors.New("frontmatter termo is empty")
	case body == "":
		return GlossaryTerm{}, errors.New("definition body is empty")
	}
	if name := strings.TrimSuffix(path.Base(file), ".md"); name != meta.ID {
		return GlossaryTerm{}, fmt.Errorf("file name %q differs from id %q", name, meta.ID)
	}
	editorial, err := parseEditorial(meta.editorialFrontmatter)
	if err != nil {
		return GlossaryTerm{}, err
	}

	return GlossaryTerm{
		ID:                 meta.ID,
		Term:               strings.TrimSpace(meta.Termo),
		DefinitionMarkdown: body,
		Editorial:          editorial,
	}, nil
}

// ListGlossary returns every term with its definition, alphabetically.
func (r *Runtime) ListGlossary() []GlossaryTerm {
	glossary := r.content().glossary
	terms := make([]GlossaryTerm, len(glossary))
	copy(terms, glossary)
	return terms
}
