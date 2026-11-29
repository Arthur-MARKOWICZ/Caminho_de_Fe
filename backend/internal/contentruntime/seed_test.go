package contentruntime

import (
	"context"
	"database/sql"
	"io/fs"
	"os"
	"testing/fstest"
	"time"

	"caminho-de-fe/backend/internal/db"
)

// Load is the test helper behind mustLoad, loadAt and loadErr: it replaces
// the content tables of store with the package in dir (tests reopen the same
// store after changing the package) and opens the runtime from the database.
// Production code opens with OpenDB and the content store.
//
// The real import lives in contentstore, which imports this package, so these
// tests write the rows with the generated queries instead.
func Load(dir string, store db.Config) (*Runtime, error) {
	ctx := context.Background()
	sqlDB, err := db.Open(ctx, store)
	if err != nil {
		return nil, err
	}
	if err := seedRows(ctx, sqlDB, dir); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	rt, err := OpenDB(ctx, sqlDB, tableSource{q: db.New(sqlDB)})
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return rt, nil
}

func seedRows(ctx context.Context, sqlDB *sql.DB, dir string) error {
	q := db.New(sqlDB)
	if _, err := sqlDB.ExecContext(ctx, "DELETE FROM content_item"); err != nil {
		return err
	}
	at := time.Now().UTC().Truncate(time.Microsecond)
	fsys := os.DirFS(dir)
	return fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		if err := q.InsertContentItem(ctx, db.InsertContentItemParams{Path: p, CreatedAt: at}); err != nil {
			return err
		}
		id, err := q.InsertContentVersion(ctx, db.InsertContentVersionParams{Path: p, Body: string(raw), Origin: "seed", CreatedAt: at})
		if err != nil {
			return err
		}
		return q.PublishContentVersion(ctx, db.PublishContentVersionParams{Path: p, PublishedVersionID: sql.NullInt64{Int64: id, Valid: true}})
	})
}

// tableSource reads the published rows, like contentstore.Store.Published.
type tableSource struct{ q *db.Queries }

func (s tableSource) Published(ctx context.Context) (fs.FS, error) {
	rows, err := s.q.ListPublishedContent(ctx)
	if err != nil {
		return nil, err
	}
	fsys := make(fstest.MapFS, len(rows))
	for _, row := range rows {
		fsys[row.Path] = &fstest.MapFile{Data: []byte(row.Body)}
	}
	return fsys, nil
}
