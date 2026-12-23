// Package contentstore keeps the content package in PostgreSQL: one item per
// package document, identified by its path in the package, with every version
// of its text and a pointer to the published one.
//
// It imports a package directory (Seed, Replace), exports the published
// content back to files (Export) and serves it to the Content Runtime
// (Published).
package contentstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing/fstest"
	"time"

	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/db"
)

// ErrNotEmpty means Seed found content already in the database.
var ErrNotEmpty = errors.New("content store is not empty: use --replace to update it")

// ErrUnknownFile means the package directory has a file that is not a
// package document, so importing it would silently drop it.
var ErrUnknownFile = errors.New("file is not a content package document")

// ErrExportTargetNotEmpty means Export was given a directory with files.
var ErrExportTargetNotEmpty = errors.New("export directory is not empty")

const (
	originSeed    = "seed"
	originReplace = "replace"
	originAPI     = "api"
)

// Store reads and writes the content tables.
type Store struct {
	sqlDB *sql.DB
	q     *db.Queries
}

func New(sqlDB *sql.DB) *Store {
	return &Store{sqlDB: sqlDB, q: db.New(sqlDB)}
}

// Published returns the published version of every item as a file system
// with the package layout. It implements contentruntime.Source.
func (s *Store) Published(ctx context.Context) (fs.FS, error) {
	return publishedFS(ctx, s.q)
}

func publishedFS(ctx context.Context, q *db.Queries) (fs.FS, error) {
	rows, err := q.ListPublishedContent(ctx)
	if err != nil {
		return nil, fmt.Errorf("list published content: %w", err)
	}
	fsys := make(fstest.MapFS, len(rows))
	for _, row := range rows {
		fsys[row.Path] = &fstest.MapFile{Data: []byte(row.Body), Mode: 0o444}
	}
	return fsys, nil
}

// Report counts what Replace did to the items.
type Report struct {
	Added, Changed, Unpublished, Unchanged int
}

func (r Report) String() string {
	return fmt.Sprintf("adicionados: %d, alterados: %d, despublicados: %d, inalterados: %d",
		r.Added, r.Changed, r.Unpublished, r.Unchanged)
}

// Seed validates the package in dir and imports every document as an item
// with one published version. It refuses a database that already has items
// and writes nothing when the package is invalid.
func (s *Store) Seed(ctx context.Context, dir string) error {
	docs, err := readPackage(dir)
	if err != nil {
		return err
	}
	return s.inTx(ctx, func(q *db.Queries) error {
		total, err := q.CountContentItems(ctx)
		if err != nil {
			return fmt.Errorf("count content items: %w", err)
		}
		if total > 0 {
			return ErrNotEmpty
		}
		at := now()
		for _, doc := range docs {
			if err := q.InsertContentItem(ctx, db.InsertContentItemParams{Path: doc.path, CreatedAt: at}); err != nil {
				return fmt.Errorf("insert %s: %w", doc.path, err)
			}
			if err := addAndPublish(ctx, q, doc, originSeed, at); err != nil {
				return err
			}
		}
		return nil
	})
}

// Replace validates the package in dir and makes the published content equal
// to it, in one transaction: a new published version only for documents whose
// text changed, new items for new documents, and unpublished items for
// documents no longer in the package. Every version is kept.
func (s *Store) Replace(ctx context.Context, dir string) (Report, error) {
	docs, err := readPackage(dir)
	if err != nil {
		return Report{}, err
	}
	var report Report
	err = s.inTx(ctx, func(q *db.Queries) error {
		rows, err := q.ListContentItemsWithLatest(ctx)
		if err != nil {
			return fmt.Errorf("list content items: %w", err)
		}
		existing := make(map[string]db.ListContentItemsWithLatestRow, len(rows))
		for _, row := range rows {
			existing[row.Path] = row
		}

		at := now()
		inPackage := make(map[string]bool, len(docs))
		for _, doc := range docs {
			inPackage[doc.path] = true
			row, ok := existing[doc.path]
			switch {
			case !ok:
				if err := q.InsertContentItem(ctx, db.InsertContentItemParams{Path: doc.path, CreatedAt: at}); err != nil {
					return fmt.Errorf("insert %s: %w", doc.path, err)
				}
				if err := addAndPublish(ctx, q, doc, originReplace, at); err != nil {
					return err
				}
				report.Added++
			case row.PublishedVersionID.Valid && row.PublishedBody.String == doc.body:
				report.Unchanged++
			case !row.PublishedVersionID.Valid && row.HasLatest && row.LatestBody == doc.body:
				// Back in the package as it was: publish the existing version.
				if err := publish(ctx, q, doc.path, row.LatestVersionID); err != nil {
					return err
				}
				report.Changed++
			default:
				if err := addAndPublish(ctx, q, doc, originReplace, at); err != nil {
					return err
				}
				report.Changed++
			}
		}

		for _, row := range rows {
			if inPackage[row.Path] || !row.PublishedVersionID.Valid {
				continue
			}
			if err := unpublish(ctx, q, row.Path); err != nil {
				return err
			}
			report.Unpublished++
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	return report, nil
}

// AddMissing validates the package in dir and, in one transaction, imports
// and publishes only the documents whose path has no item (published or
// not). Existing items are never touched. Before committing it validates the
// resulting published set with the package validation the admin publish and
// unpublish also run (not the per-document publish criteria: the repository
// package is already fully published); on failure nothing is written. Report.Added counts new items and Report.Unchanged the ones that
// already existed.
func (s *Store) AddMissing(ctx context.Context, dir string) (Report, error) {
	docs, err := readPackage(dir)
	if err != nil {
		return Report{}, err
	}
	var report Report
	err = s.inTx(ctx, func(q *db.Queries) error {
		rows, err := q.ListContentItemsWithLatest(ctx)
		if err != nil {
			return fmt.Errorf("list content items: %w", err)
		}
		existing := make(map[string]bool, len(rows))
		for _, row := range rows {
			existing[row.Path] = true
		}
		at := now()
		var added []string
		for _, doc := range docs {
			if existing[doc.path] {
				report.Unchanged++
				continue
			}
			if err := q.InsertContentItem(ctx, db.InsertContentItemParams{Path: doc.path, CreatedAt: at}); err != nil {
				return fmt.Errorf("insert %s: %w", doc.path, err)
			}
			if err := addAndPublish(ctx, q, doc, originSeed, at); err != nil {
				return err
			}
			added = append(added, doc.path)
		}
		report.Added = len(added)
		if len(added) == 0 {
			return nil
		}
		candidate, err := publishedFS(ctx, q)
		if err != nil {
			return err
		}
		// Same package validation the admin publish and unpublish run before commit.
		if issues := contentruntime.ValidatePackage(candidate); len(issues) > 0 {
			return fmt.Errorf("published content would be invalid after adding %d document(s): %s (%s)", len(added), issues[0].Message, issues[0].Code)
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	return report, nil
}

// Export writes the published version of every item to dir, at the item's
// path. dir must be empty or not exist. The database is only read.
func (s *Store) Export(ctx context.Context, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read export directory: %w", err)
	}
	if len(entries) > 0 {
		return fmt.Errorf("%w: %s", ErrExportTargetNotEmpty, dir)
	}
	rows, err := s.q.ListPublishedContent(ctx)
	if err != nil {
		return fmt.Errorf("list published content: %w", err)
	}
	for _, row := range rows {
		target := filepath.Join(dir, filepath.FromSlash(row.Path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("export %s: %w", row.Path, err)
		}
		if err := os.WriteFile(target, []byte(row.Body), 0o644); err != nil {
			return fmt.Errorf("export %s: %w", row.Path, err)
		}
	}
	return nil
}

type document struct {
	path, body string
}

// readPackage lists the package documents in dir, refusing unknown files,
// and validates the whole package with the runtime rules.
func readPackage(dir string) ([]document, error) {
	fsys := os.DirFS(dir)
	var docs []document
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !IsPackagePath(p) {
			return fmt.Errorf("%w: %s", ErrUnknownFile, p)
		}
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		docs = append(docs, document{path: p, body: string(raw)})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read package %s: %w", dir, err)
	}
	if _, err := contentruntime.Build(fsys); err != nil {
		return nil, fmt.Errorf("invalid package %s: %w", dir, err)
	}
	return docs, nil
}

// IsPackagePath reports whether p (slash separated, relative) is a place
// where the package keeps a document.
func IsPackagePath(p string) bool {
	if p != path.Clean(p) || strings.HasPrefix(p, "/") || strings.HasPrefix(p, "../") {
		return false
	}
	dir, name := path.Split(p)
	dir = strings.TrimSuffix(dir, "/")
	switch {
	case p == "catalog.yaml", p == "library/categorias.yaml":
		return true
	case dir == "quizzes":
		return strings.HasSuffix(name, ".yaml")
	case dir == "lessons", dir == "glossary", dir == "timeline", dir == "prayers", dir == "saints", dir == "devotions", dir == "virtues", dir == "sins":
		return strings.HasSuffix(name, ".md")
	case dir == "library" || strings.HasPrefix(dir, "library/"):
		return strings.HasSuffix(name, ".md")
	}
	return false
}

func addAndPublish(ctx context.Context, q *db.Queries, doc document, origin string, at time.Time) error {
	id, err := q.InsertContentVersion(ctx, db.InsertContentVersionParams{Path: doc.path, Body: doc.body, Origin: origin, CreatedAt: at})
	if err != nil {
		return fmt.Errorf("insert version of %s: %w", doc.path, err)
	}
	return publish(ctx, q, doc.path, id)
}

// publish makes the version the item's published one: the previous published
// version becomes superseded, so there is at most one published per item.
func publish(ctx context.Context, q *db.Queries, p string, versionID int64) error {
	if err := q.SupersedePublishedVersion(ctx, p); err != nil {
		return fmt.Errorf("supersede published %s: %w", p, err)
	}
	if err := q.SetContentVersionState(ctx, db.SetContentVersionStateParams{ID: versionID, State: string(StatePublished)}); err != nil {
		return fmt.Errorf("publish version of %s: %w", p, err)
	}
	if err := q.PublishContentVersion(ctx, db.PublishContentVersionParams{Path: p, PublishedVersionID: sql.NullInt64{Int64: versionID, Valid: true}}); err != nil {
		return fmt.Errorf("publish %s: %w", p, err)
	}
	return nil
}

// unpublish clears the item's published pointer; the version stays in the
// history as superseded.
func unpublish(ctx context.Context, q *db.Queries, p string) error {
	if err := q.UnpublishContentItem(ctx, p); err != nil {
		return fmt.Errorf("unpublish %s: %w", p, err)
	}
	if err := q.SupersedePublishedVersion(ctx, p); err != nil {
		return fmt.Errorf("supersede published %s: %w", p, err)
	}
	return nil
}

// inTx runs fn in a transaction that holds the content items lock, so two
// imports never interleave.
func (s *Store) inTx(ctx context.Context, fn func(q *db.Queries) error) error {
	tx, err := s.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin content import: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	q := s.q.WithTx(tx)
	if err := q.LockContentItems(ctx); err != nil {
		return fmt.Errorf("lock content items: %w", err)
	}
	if err := fn(q); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit content import: %w", err)
	}
	return nil
}

func now() time.Time {
	return time.Now().UTC().Truncate(time.Microsecond)
}
