// Package contenttest opens a Content Runtime for tests the same way the
// server does: the package directory goes into the content store in
// PostgreSQL, and the runtime is built from the published versions.
package contenttest

import (
	"context"
	"errors"
	"testing"

	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/contentstore"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

// Open imports dir into store (content seed on an empty store, content seed
// --replace otherwise) and opens the runtime from the database. The caller
// closes the runtime.
func Open(dir string, store db.Config) (*contentruntime.Runtime, *contentstore.Store, error) {
	ctx := context.Background()
	sqlDB, err := db.Open(ctx, store)
	if err != nil {
		return nil, nil, err
	}
	cs := contentstore.New(sqlDB)
	if err := cs.Seed(ctx, dir); errors.Is(err, contentstore.ErrNotEmpty) {
		_, err = cs.Replace(ctx, dir)
		if err != nil {
			_ = sqlDB.Close()
			return nil, nil, err
		}
	} else if err != nil {
		_ = sqlDB.Close()
		return nil, nil, err
	}
	rt, err := contentruntime.OpenDB(ctx, sqlDB, cs)
	if err != nil {
		_ = sqlDB.Close()
		return nil, nil, err
	}
	return rt, cs, nil
}

// Load opens dir in a fresh test database and closes it when the test ends.
func Load(t testing.TB, dir string) *contentruntime.Runtime {
	t.Helper()
	rt, _, err := Open(dir, dbtest.Config(t))
	if err != nil {
		t.Fatalf("contenttest.Load(%s): %v", dir, err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return rt
}
