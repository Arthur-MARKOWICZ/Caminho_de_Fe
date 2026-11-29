package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/contenttest"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

// openStoreFixture serves the fixture from the content store and returns the
// runtime, its router and direct access to the content tables.
func openStoreFixture(t *testing.T) (*contentruntime.Runtime, http.Handler, *db.Queries) {
	t.Helper()
	store := dbtest.Config(t)
	rt, _, err := contenttest.Open(fixtureContentDir(t), store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	sqlDB, err := db.Open(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return rt, newRouter(t, rt, ""), db.New(sqlDB)
}

func getPath(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// addVersion stores a new version of path; it is published only when publish is true.
func addVersion(t *testing.T, q *db.Queries, path, body string, publish bool) {
	t.Helper()
	ctx := context.Background()
	id, err := q.InsertContentVersion(ctx, db.InsertContentVersionParams{Path: path, Body: body, Origin: "replace", CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	if publish {
		if err := q.PublishContentVersion(ctx, db.PublishContentVersionParams{Path: path, PublishedVersionID: sql.NullInt64{Int64: id, Valid: true}}); err != nil {
			t.Fatal(err)
		}
	}
}

func publishedBody(t *testing.T, q *db.Queries, path string) string {
	t.Helper()
	rows, err := q.ListPublishedContent(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Path == path {
			return row.Body
		}
	}
	t.Fatalf("%s is not published", path)
	return ""
}

func TestUnpublishedTermIsAbsentFromGlossary(t *testing.T) {
	rt, h, q := openStoreFixture(t)
	if !strings.Contains(getPath(t, h, "/api/v1/glossary").Body.String(), `"id":"trilha"`) {
		t.Fatal("fixture glossary does not list trilha")
	}
	if err := q.UnpublishContentItem(context.Background(), "glossary/trilha.md"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Reload(context.Background()); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if body := getPath(t, h, "/api/v1/glossary").Body.String(); strings.Contains(body, `"id":"trilha"`) {
		t.Fatalf("unpublished term still listed: %s", body)
	}
}

func TestNewerUnpublishedVersionIsNotServed(t *testing.T) {
	rt, h, q := openStoreFixture(t)
	const path = "lessons/primeira-licao.md"
	current := publishedBody(t, q, path)
	addVersion(t, q, path, strings.Replace(current, "title: ", "title: Rascunho ", 1), false)
	if err := rt.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	if body := getPath(t, h, "/api/v1/lessons/primeira-licao").Body.String(); strings.Contains(body, "Rascunho") {
		t.Fatalf("unpublished version served: %s", body)
	}
}

func TestReloadServesNewPublishedVersionWithoutNewServer(t *testing.T) {
	rt, h, q := openStoreFixture(t)
	const path = "lessons/primeira-licao.md"
	current := publishedBody(t, q, path)
	addVersion(t, q, path, strings.Replace(current, "title: ", "title: Revista ", 1), true)

	if body := getPath(t, h, "/api/v1/lessons/primeira-licao").Body.String(); strings.Contains(body, "Revista") {
		t.Fatal("new version served before Reload")
	}
	if err := rt.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	rec := getPath(t, h, "/api/v1/lessons/primeira-licao")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"title":"Revista `) {
		t.Fatalf("after Reload: %d %s, want the new title", rec.Code, rec.Body.String())
	}
}
