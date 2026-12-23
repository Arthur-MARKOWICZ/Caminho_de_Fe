package contentstore

import (
	"errors"
	"io/fs"
	"testing"
)

func TestIsPackagePathRejectsTraversalAndUncleanPaths(t *testing.T) {
	for _, p := range []string{"library/../../x.md", "../lessons/x.md", "/lessons/x.md", "lessons//x.md", "lessons/./x.md", "library/a/../b.md"} {
		if IsPackagePath(p) {
			t.Errorf("IsPackagePath(%q) = true", p)
		}
	}
	for _, p := range []string{"lessons/x.md", "library/sobre/x.md", "catalog.yaml", "library/categorias.yaml", "quizzes/x.yaml"} {
		if !IsPackagePath(p) {
			t.Errorf("IsPackagePath(%q) = false", p)
		}
	}
}

func TestItemType(t *testing.T) {
	cases := map[string]string{
		"catalog.yaml": TypeCatalog, "library/categorias.yaml": TypeLibraryCategories, "lessons/a.md": TypeLesson,
		"quizzes/a.yaml": TypeQuiz, "glossary/a.md": TypeGlossary, "timeline/a.md": TypeTimeline,
		"library/x/a.md": TypeLibrary, "prayers/a.md": TypePrayer, "saints/a.md": TypeSaint, "devotions/a.md": TypeDevotion, "virtues/a.md": TypeVirtue, "sins/a.md": TypeSin, "nada.txt": "",
	}
	for p, want := range cases {
		if got := ItemType(p); got != want {
			t.Errorf("ItemType(%q) = %q, want %q", p, got, want)
		}
	}
}

// PublishedFS dentro da transação já enxerga a publicação, e a transação
// desfeita não deixa rastro no público.
func TestTxPublishedFSSeesPendingPublishAndRollbackLeavesNothing(t *testing.T) {
	e := newAuthoring(t)
	v := e.save(t, "lessons/nova.md", "---\nid: nova\n---\ncorpo\n", nil)
	e.step(t, func(tx *Tx) (Version, error) { return tx.Submit(e.ctx, "lessons/nova.md") })

	boom := errors.New("validação recusou")
	err := e.tx(t, func(tx *Tx) error {
		if _, err := tx.Publish(e.ctx, "lessons/nova.md"); err != nil {
			return err
		}
		fsys, err := tx.PublishedFS(e.ctx)
		if err != nil {
			return err
		}
		if _, err := fs.Stat(fsys, "lessons/nova.md"); err != nil {
			t.Errorf("candidate lacks the version being published: %v", err)
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	pub, err := e.s.Published(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(pub, "lessons/nova.md"); err == nil {
		t.Error("rolled back publish reached the public package")
	}
	if got, err := e.s.GetVersion(e.ctx, "lessons/nova.md", v.ID); err != nil || got.State != StateInReview {
		t.Errorf("version after rollback = %+v, %v; want in_review", got, err)
	}
}
