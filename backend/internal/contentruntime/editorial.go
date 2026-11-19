package contentruntime

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// ErrInvalidEditorial marks editorial metadata that breaks the package rules.
// Loaders wrap it inside their own sentinel (ErrInvalidLibrary, ...), so both
// match with errors.Is.
var ErrInvalidEditorial = errors.New("invalid editorial metadata")

const (
	NatureDoctrinal     = "doutrinaria"
	NatureHistorical    = "historica"
	NatureInterpretive  = "interpretativa"
	EditorialDraft      = "draft"
	EditorialPublished  = "published"
	editorialDateLayout = "2006-01-02"
)

var natures = map[string]bool{NatureDoctrinal: true, NatureHistorical: true, NatureInterpretive: true}

var referenceKinds = map[string]bool{"catecismo": true, "biblia": true, "concilio": true, "magisterio": true, "outra": true}

// Reference is a source that supports a content item.
type Reference struct {
	Kind     string // catecismo | biblia | concilio | magisterio | outra
	Citation string
	URL      string // "" when absent
}

// Editorial is the editorial metadata of one content item. Optional fields
// are "" when absent; Status is derived.
type Editorial struct {
	Nature         string
	References     []Reference
	Editor         string
	Theme          string
	PublishedOn    string // AAAA-MM-DD
	LastReviewedOn string // AAAA-MM-DD
	Status         string // draft | published
}

// editorialFrontmatter holds the editorial keys shared by every content file.
// It is embedded with `yaml:",inline"` in each file's frontmatter struct.
type editorialFrontmatter struct {
	Natureza              string          `yaml:"natureza"`
	Referencias           []referenceFile `yaml:"referencias"`
	ResponsavelEditorial  string          `yaml:"responsavelEditorial"`
	ClassificacaoTematica string          `yaml:"classificacaoTematica"`
	DataPublicacao        string          `yaml:"dataPublicacao"`
	DataUltimaRevisao     string          `yaml:"dataUltimaRevisao"`
}

type referenceFile struct {
	Tipo    string `yaml:"tipo"`
	Citacao string `yaml:"citacao"`
	URL     string `yaml:"url"`
}

// parseEditorial validates the editorial keys and derives the status.
func parseEditorial(fm editorialFrontmatter) (Editorial, error) {
	nature := strings.TrimSpace(fm.Natureza)
	if nature == "" {
		return Editorial{}, fmt.Errorf("%w: natureza is missing", ErrInvalidEditorial)
	}
	if !natures[nature] {
		return Editorial{}, fmt.Errorf("%w: natureza %q is not doutrinaria, historica or interpretativa", ErrInvalidEditorial, nature)
	}

	refs := make([]Reference, 0, len(fm.Referencias))
	for i, rf := range fm.Referencias {
		ref, err := parseReference(rf)
		if err != nil {
			return Editorial{}, fmt.Errorf("%w: referencias[%d]: %v", ErrInvalidEditorial, i, err)
		}
		refs = append(refs, ref)
	}

	published, err := parseEditorialDate("dataPublicacao", fm.DataPublicacao)
	if err != nil {
		return Editorial{}, err
	}
	reviewed, err := parseEditorialDate("dataUltimaRevisao", fm.DataUltimaRevisao)
	if err != nil {
		return Editorial{}, err
	}
	if published != "" && reviewed != "" && reviewed < published {
		return Editorial{}, fmt.Errorf("%w: dataUltimaRevisao %s is before dataPublicacao %s", ErrInvalidEditorial, reviewed, published)
	}

	ed := Editorial{
		Nature:         nature,
		References:     refs,
		Editor:         strings.TrimSpace(fm.ResponsavelEditorial),
		Theme:          strings.TrimSpace(fm.ClassificacaoTematica),
		PublishedOn:    published,
		LastReviewedOn: reviewed,
		Status:         EditorialDraft,
	}
	// The editor is optional: an item may be published without naming one.
	if ed.Theme != "" && ed.PublishedOn != "" && ed.LastReviewedOn != "" && len(ed.References) > 0 {
		ed.Status = EditorialPublished
	}
	return ed, nil
}

func parseReference(rf referenceFile) (Reference, error) {
	kind := strings.TrimSpace(rf.Tipo)
	if !referenceKinds[kind] {
		return Reference{}, fmt.Errorf("tipo %q is not catecismo, biblia, concilio, magisterio or outra", kind)
	}
	citation := strings.TrimSpace(rf.Citacao)
	if citation == "" {
		return Reference{}, errors.New("citacao is empty")
	}
	raw := strings.TrimSpace(rf.URL)
	if raw != "" {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return Reference{}, fmt.Errorf("url %q is not an absolute http(s) URL", raw)
		}
	}
	return Reference{Kind: kind, Citation: citation, URL: raw}, nil
}

// parseEditorialDate accepts "" (absent) or a real day in AAAA-MM-DD.
func parseEditorialDate(field, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if _, err := time.Parse(editorialDateLayout, value); err != nil {
		return "", fmt.Errorf("%w: %s %q is not a valid AAAA-MM-DD date", ErrInvalidEditorial, field, value)
	}
	return value, nil
}
