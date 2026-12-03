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

var ErrInvalidLibrary = errors.New("invalid library")
var ErrLibraryEntryNotFound = errors.New("library entry not found")

const libraryCategoriesFile = "categorias.yaml"

// LibraryCategory is one entry of the fixed, ordered category list.
type LibraryCategory struct {
	ID    string
	Title string
}

// LibraryEntry is reference material outside trails.
type LibraryEntry struct {
	ID           string
	Title        string
	CategoryID   string
	Summary      string
	BodyMarkdown string
	Editorial    Editorial
	Related      []Related
	file         string
}

// LibraryEntrySummary is a library entry without its body.
type LibraryEntrySummary struct {
	ID         string
	Title      string
	CategoryID string
	Summary    string
	// Nature is the entry's editorial nature (Editorial.Nature).
	Nature string
}

// Library is the list view: categories in package order and every entry
// ordered by category order, then title.
type Library struct {
	Categories []LibraryCategory
	Entries    []LibraryEntrySummary
}

type library struct {
	categories []LibraryCategory
	entries    []LibraryEntry // sorted
	byID       map[string]LibraryEntry
}

type libraryFrontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string   `yaml:"id"`
	Title                string   `yaml:"title"`
	Categoria            string   `yaml:"categoria"`
	Resumo               string   `yaml:"resumo"`
	Relacionados         []string `yaml:"relacionados"`
}

// loadLibrary reads content/library/**/*.md and content/library/categorias.yaml.
// The directory is optional; without it the library is empty.
func loadLibrary(fsys fs.FS) (library, error) {
	dir := "library"
	lib := library{
		categories: []LibraryCategory{},
		entries:    []LibraryEntry{},
		byID:       map[string]LibraryEntry{},
	}

	info, err := fs.Stat(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return lib, nil
	}
	if err != nil {
		return library{}, fmt.Errorf("%w: stat %s: %v", ErrInvalidLibrary, dir, err)
	}
	if !info.IsDir() {
		return library{}, fmt.Errorf("%w: %s is not a directory", ErrInvalidLibrary, dir)
	}

	var files []string
	err = fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return library{}, fmt.Errorf("%w: walk %s: %v", ErrInvalidLibrary, dir, err)
	}
	sort.Strings(files)

	categoriesPath := path.Join(dir, libraryCategoriesFile)
	categories, err := loadLibraryCategories(fsys, categoriesPath, len(files) > 0)
	if err != nil {
		return library{}, err
	}
	lib.categories = categories

	order := make(map[string]int, len(categories))
	for i, c := range categories {
		order[c.ID] = i
	}

	pathByID := make(map[string]string, len(files))
	for _, file := range files {
		entry, err := parseLibraryFile(fsys, file)
		if err != nil {
			return library{}, fmt.Errorf("%w: %s: %w", ErrInvalidLibrary, file, err)
		}
		if _, ok := order[entry.CategoryID]; !ok {
			return library{}, fmt.Errorf("%w: %s: unknown category %q", ErrInvalidLibrary, file, entry.CategoryID)
		}
		if prev, dup := pathByID[entry.ID]; dup {
			return library{}, fmt.Errorf("%w: entry id %q repeated in %s and %s", ErrInvalidLibrary, entry.ID, prev, file)
		}
		pathByID[entry.ID] = file
		lib.byID[entry.ID] = entry
		lib.entries = append(lib.entries, entry)
	}

	sort.SliceStable(lib.entries, func(i, j int) bool {
		a, b := lib.entries[i], lib.entries[j]
		if order[a.CategoryID] != order[b.CategoryID] {
			return order[a.CategoryID] < order[b.CategoryID]
		}
		return lessFolded(a.Title, a.ID, b.Title, b.ID)
	})
	return lib, nil
}

func loadLibraryCategories(fsys fs.FS, file string, required bool) ([]LibraryCategory, error) {
	raw, err := fs.ReadFile(fsys, file)
	if errors.Is(err, fs.ErrNotExist) {
		if required {
			return nil, fmt.Errorf("%w: %s is required when library entries exist", ErrInvalidLibrary, file)
		}
		return []LibraryCategory{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: read %s: %v", ErrInvalidLibrary, file, err)
	}

	var listed []struct {
		ID    string `yaml:"id"`
		Title string `yaml:"title"`
	}
	if err := yaml.Unmarshal(raw, &listed); err != nil {
		return nil, fmt.Errorf("%w: parse %s: %v", ErrInvalidLibrary, file, err)
	}

	categories := make([]LibraryCategory, 0, len(listed))
	seen := make(map[string]struct{}, len(listed))
	for i, c := range listed {
		if c.ID == "" || c.Title == "" {
			return nil, fmt.Errorf("%w: %s: category %d needs id and title", ErrInvalidLibrary, file, i+1)
		}
		if _, dup := seen[c.ID]; dup {
			return nil, fmt.Errorf("%w: %s: category id %q repeated", ErrInvalidLibrary, file, c.ID)
		}
		seen[c.ID] = struct{}{}
		categories = append(categories, LibraryCategory{ID: c.ID, Title: c.Title})
	}
	return categories, nil
}

func parseLibraryFile(fsys fs.FS, file string) (LibraryEntry, error) {
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return LibraryEntry{}, err
	}
	fm, body, err := splitFrontmatter(raw)
	if err != nil {
		return LibraryEntry{}, err
	}
	var meta libraryFrontmatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return LibraryEntry{}, fmt.Errorf("frontmatter: %w", err)
	}

	switch {
	case meta.ID == "":
		return LibraryEntry{}, errors.New("frontmatter id is empty")
	case meta.Title == "":
		return LibraryEntry{}, errors.New("frontmatter title is empty")
	case meta.Categoria == "":
		return LibraryEntry{}, errors.New("frontmatter categoria is empty")
	case strings.TrimSpace(meta.Resumo) == "":
		return LibraryEntry{}, errors.New("frontmatter resumo is empty")
	case body == "":
		return LibraryEntry{}, errors.New("markdown body is empty")
	}
	if name := strings.TrimSuffix(path.Base(file), ".md"); name != meta.ID {
		return LibraryEntry{}, fmt.Errorf("file name %q differs from id %q", name, meta.ID)
	}
	editorial, err := parseEditorial(meta.editorialFrontmatter)
	if err != nil {
		return LibraryEntry{}, err
	}

	related, err := parseRelated(meta.Relacionados)
	if err != nil {
		return LibraryEntry{}, err
	}

	return LibraryEntry{
		file:         file,
		Related:      related,
		ID:           meta.ID,
		Title:        meta.Title,
		CategoryID:   meta.Categoria,
		Summary:      strings.TrimSpace(meta.Resumo),
		BodyMarkdown: body,
		Editorial:    editorial,
	}, nil
}

// ListLibrary returns categories and entry summaries, without bodies.
func (r *Runtime) ListLibrary() Library {
	lib := r.content().library
	categories := make([]LibraryCategory, len(lib.categories))
	copy(categories, lib.categories)

	entries := make([]LibraryEntrySummary, 0, len(lib.entries))
	for _, e := range lib.entries {
		entries = append(entries, LibraryEntrySummary{
			ID:         e.ID,
			Title:      e.Title,
			CategoryID: e.CategoryID,
			Summary:    e.Summary,
			Nature:     e.Editorial.Nature,
		})
	}
	return Library{Categories: categories, Entries: entries}
}

// GetLibraryEntry returns one entry with its body.
func (r *Runtime) GetLibraryEntry(id string) (LibraryEntry, error) {
	entry, ok := r.content().library.byID[id]
	if !ok {
		return LibraryEntry{}, fmt.Errorf("library entry %s: %w", id, ErrLibraryEntryNotFound)
	}
	return entry, nil
}
