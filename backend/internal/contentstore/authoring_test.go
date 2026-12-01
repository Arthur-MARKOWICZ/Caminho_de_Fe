package contentstore

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/db"
)

const lessonPath = "lessons/primeira-licao.md"

type authoringEnv struct {
	s     *Store
	q     *db.Queries
	actor audit.Actor
	ctx   context.Context
}

// newAuthoring seeds the fixture package and returns a store plus an author.
func newAuthoring(t *testing.T) authoringEnv {
	t.Helper()
	s, q := newStore(t)
	ctx := context.Background()
	if err := s.Seed(ctx, fixtureDir(t)); err != nil {
		t.Fatal(err)
	}
	learner, err := q.CreateLearner(ctx, db.CreateLearnerParams{Email: "admin@example.com", PasswordHash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	return authoringEnv{s: s, q: q, ctx: ctx, actor: audit.Actor{Account: learner.ID, Channel: audit.ChannelSession}}
}

func (e authoringEnv) tx(t *testing.T, fn func(tx *Tx) error) error {
	t.Helper()
	return e.s.WithTx(e.ctx, fn)
}

func (e authoringEnv) save(t *testing.T, path, body string, base *int64) Version {
	t.Helper()
	var v Version
	err := e.tx(t, func(tx *Tx) (err error) { v, err = tx.SaveDraft(e.ctx, e.actor, path, body, base); return })
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	return v
}

func (e authoringEnv) step(t *testing.T, f func(tx *Tx) (Version, error)) Version {
	t.Helper()
	var v Version
	err := e.tx(t, func(tx *Tx) (err error) { v, err = f(tx); return })
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func (e authoringEnv) latestID(t *testing.T, path string) int64 {
	t.Helper()
	h, err := e.s.History(e.ctx, path)
	if err != nil || len(h) == 0 {
		t.Fatalf("History = %v, %v", h, err)
	}
	return h[0].ID
}

func ptr(i int64) *int64 { return &i }

func TestCreateDraftOfNewItemIsNotPublic(t *testing.T) {
	e := newAuthoring(t)
	v := e.save(t, "lessons/nova.md", "texto novo", nil)
	if v.State != StateDraft || v.Origin != "api" || v.Channel != "session" || v.AuthorID == nil || *v.AuthorID != e.actor.Account || v.BaseVersionID != nil {
		t.Errorf("version = %+v", v)
	}
	if _, ok := publishedPaths(t, e.s)["lessons/nova.md"]; ok {
		t.Error("draft of a new item is public")
	}
	items, err := e.s.ListItems(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if it.Path == "lessons/nova.md" && (it.State != StateDraft || it.OpenVersionID == nil) {
			t.Errorf("summary = %+v", it)
		}
	}
	// Creating the same item again without a base is a conflict.
	err = e.tx(t, func(tx *Tx) error {
		_, err := tx.SaveDraft(e.ctx, e.actor, "lessons/nova.md", "outro", nil)
		return err
	})
	if !errors.Is(err, ErrConflict) {
		t.Errorf("second create err = %v; want conflict", err)
	}
}

func TestSaveRejectsBadInput(t *testing.T) {
	e := newAuthoring(t)
	err := e.tx(t, func(tx *Tx) error { _, err := tx.SaveDraft(e.ctx, e.actor, "outro/x.md", "x", nil); return err })
	if !errors.Is(err, ErrInvalidPath) {
		t.Errorf("bad path err = %v", err)
	}
	err = e.tx(t, func(tx *Tx) error { _, err := tx.SaveDraft(e.ctx, audit.Actor{}, "lessons/x.md", "x", nil); return err })
	if !errors.Is(err, ErrNoActor) {
		t.Errorf("no actor err = %v", err)
	}
}

func TestEditingPublishedItemKeepsPublicVersion(t *testing.T) {
	e := newAuthoring(t)
	before := publishedPaths(t, e.s)[lessonPath]
	base := e.latestID(t, lessonPath)
	v := e.save(t, lessonPath, before+"\nedição", ptr(base))
	if v.State != StateDraft || v.BaseVersionID == nil || *v.BaseVersionID != base {
		t.Errorf("draft = %+v", v)
	}
	if got := publishedPaths(t, e.s)[lessonPath]; got != before {
		t.Error("public text changed by saving a draft")
	}
}

func TestSavingDraftAgainSupersedesPreviousOne(t *testing.T) {
	e := newAuthoring(t)
	d1 := e.save(t, lessonPath, "um", ptr(e.latestID(t, lessonPath)))
	d2 := e.save(t, lessonPath, "dois", ptr(d1.ID))
	if d2.ID == d1.ID {
		t.Fatal("same version id reused; stale editors could not be detected")
	}
	old, err := e.s.GetVersion(e.ctx, lessonPath, d1.ID)
	if err != nil || old.State != StateSuperseded {
		t.Errorf("old draft = %+v, %v", old, err)
	}
	open := 0
	h, _ := e.s.History(e.ctx, lessonPath)
	for _, v := range h {
		if v.State == StateDraft || v.State == StateInReview {
			open++
		}
	}
	if open != 1 {
		t.Errorf("open versions = %d; want 1", open)
	}
}

func TestStaleEditIsConflictAndWritesNothing(t *testing.T) {
	e := newAuthoring(t)
	base := e.latestID(t, lessonPath)
	first := e.save(t, lessonPath, "primeiro", ptr(base))
	err := e.tx(t, func(tx *Tx) error {
		_, err := tx.SaveDraft(e.ctx, e.actor, lessonPath, "segundo", ptr(base))
		return err
	})
	var ce *ConflictError
	if !errors.Is(err, ErrConflict) || !errors.As(err, &ce) || ce.Base != base || ce.Current != first.ID {
		t.Fatalf("err = %v; want conflict base %d current %d", err, base, first.ID)
	}
	h, _ := e.s.History(e.ctx, lessonPath)
	if h[0].ID != first.ID || h[0].Body != "primeiro" || h[0].State != StateDraft {
		t.Errorf("first editor's version was lost: %+v", h[0])
	}
	if len(h) != 2 {
		t.Errorf("versions = %d; want 2 (seed + first draft)", len(h))
	}
}

func TestConcurrentEditsOneWins(t *testing.T) {
	e := newAuthoring(t)
	base := e.latestID(t, lessonPath)
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = e.s.WithTx(e.ctx, func(tx *Tx) error {
				_, err := tx.SaveDraft(e.ctx, e.actor, lessonPath, strings.Repeat("x", i+1), ptr(base))
				return err
			})
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case !errors.Is(err, ErrConflict):
			t.Errorf("unexpected error: %v", err)
		}
	}
	if ok != 1 {
		t.Errorf("successful saves = %d; want exactly 1", ok)
	}
}

func TestEditingUnknownBaseOnMissingItem(t *testing.T) {
	e := newAuthoring(t)
	err := e.tx(t, func(tx *Tx) error {
		_, err := tx.SaveDraft(e.ctx, e.actor, "lessons/fantasma.md", "x", ptr(7))
		return err
	})
	if !errors.Is(err, ErrConflict) {
		t.Errorf("err = %v; want conflict", err)
	}
	if items, _ := e.s.ListItems(e.ctx); len(items) != len(publishedPaths(t, e.s)) {
		t.Error("failed save left an item behind")
	}
}

func TestSubmitReturnWithNoteAndEditing(t *testing.T) {
	e := newAuthoring(t)
	d := e.save(t, lessonPath, "rascunho", ptr(e.latestID(t, lessonPath)))
	if v := e.step(t, func(tx *Tx) (Version, error) { return tx.Submit(e.ctx, lessonPath) }); v.State != StateInReview || v.ID != d.ID {
		t.Fatalf("submit = %+v", v)
	}
	// In review: no edits.
	err := e.tx(t, func(tx *Tx) error { _, err := tx.SaveDraft(e.ctx, e.actor, lessonPath, "x", ptr(d.ID)); return err })
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("edit in review err = %v", err)
	}
	err = e.tx(t, func(tx *Tx) error { _, err := tx.Return(e.ctx, lessonPath, "  "); return err })
	if !errors.Is(err, ErrNoteRequired) {
		t.Errorf("empty note err = %v", err)
	}
	r := e.step(t, func(tx *Tx) (Version, error) { return tx.Return(e.ctx, lessonPath, "falta referência") })
	if r.State != StateDraft || r.Note != "falta referência" {
		t.Fatalf("return = %+v", r)
	}
	// Edit after the return: a new draft; the note stays in the history.
	e.save(t, lessonPath, "corrigido", ptr(d.ID))
	h, _ := e.s.History(e.ctx, lessonPath)
	found := false
	for _, v := range h {
		if v.Note == "falta referência" && v.State == StateSuperseded {
			found = true
		}
	}
	if !found {
		t.Errorf("note missing from history: %+v", h)
	}
}

func TestInvalidTransitionsLeaveStateAlone(t *testing.T) {
	e := newAuthoring(t)
	// Published item without a draft: cannot submit, return or publish.
	for name, f := range map[string]func(tx *Tx) error{
		"submit":  func(tx *Tx) error { _, err := tx.Submit(e.ctx, lessonPath); return err },
		"return":  func(tx *Tx) error { _, err := tx.Return(e.ctx, lessonPath, "n"); return err },
		"publish": func(tx *Tx) error { _, err := tx.Publish(e.ctx, lessonPath); return err },
	} {
		if err := e.tx(t, f); !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("%s on published err = %v", name, err)
		}
	}
	// Draft: cannot publish without review, nor return.
	d := e.save(t, lessonPath, "x", ptr(e.latestID(t, lessonPath)))
	for name, f := range map[string]func(tx *Tx) error{
		"publish": func(tx *Tx) error { _, err := tx.Publish(e.ctx, lessonPath); return err },
		"return":  func(tx *Tx) error { _, err := tx.Return(e.ctx, lessonPath, "n"); return err },
	} {
		if err := e.tx(t, f); !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("%s on draft err = %v", name, err)
		}
	}
	if got, _ := e.s.GetVersion(e.ctx, lessonPath, d.ID); got.State != StateDraft {
		t.Errorf("state = %q after refused transitions", got.State)
	}
	// Unknown item.
	if err := e.tx(t, func(tx *Tx) error { _, err := tx.Submit(e.ctx, "lessons/nao-existe.md"); return err }); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown item err = %v", err)
	}
	// Unpublished item cannot be unpublished again.
	if err := e.tx(t, func(tx *Tx) error { return tx.Unpublish(e.ctx, "lessons/primeira-licao.md") }); err != nil {
		t.Fatal(err)
	}
	if err := e.tx(t, func(tx *Tx) error { return tx.Unpublish(e.ctx, "lessons/primeira-licao.md") }); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("double unpublish err = %v", err)
	}
}

// Full cycle: draft -> in_review -> published -> unpublished, with the public
// view following only the published pointer.
func TestFullCycleAndPublishedView(t *testing.T) {
	e := newAuthoring(t)
	orig := publishedPaths(t, e.s)[lessonPath]
	isPublic := func(want string) {
		t.Helper()
		if got := publishedPaths(t, e.s)[lessonPath]; got != want {
			t.Errorf("public text = %q; want %q", got, want)
		}
	}

	d := e.save(t, lessonPath, orig+"\nmais", ptr(e.latestID(t, lessonPath)))
	isPublic(orig) // draft
	e.step(t, func(tx *Tx) (Version, error) { return tx.Submit(e.ctx, lessonPath) })
	isPublic(orig) // in review
	if items, _ := e.s.ListItems(e.ctx); stateOf(items, lessonPath) != StateInReview {
		t.Errorf("item state = %q", stateOf(items, lessonPath))
	}
	if v := e.step(t, func(tx *Tx) (Version, error) { return tx.Publish(e.ctx, lessonPath) }); v.State != StatePublished || v.ID != d.ID {
		t.Fatalf("publish = %+v", v)
	}
	isPublic(orig + "\nmais")
	h, _ := e.s.History(e.ctx, lessonPath)
	if h[0].State != StatePublished || h[1].State != StateSuperseded {
		t.Errorf("history states = %q, %q", h[0].State, h[1].State)
	}
	if err := e.tx(t, func(tx *Tx) error { return tx.Unpublish(e.ctx, lessonPath) }); err != nil {
		t.Fatal(err)
	}
	if _, ok := publishedPaths(t, e.s)[lessonPath]; ok {
		t.Error("unpublished item still public")
	}
	if items, _ := e.s.ListItems(e.ctx); stateOf(items, lessonPath) != StateUnpublished {
		t.Errorf("item state = %q", stateOf(items, lessonPath))
	}
	// Edit after unpublishing: draft, still not public.
	e.save(t, lessonPath, "volta", ptr(e.latestID(t, lessonPath)))
	if _, ok := publishedPaths(t, e.s)[lessonPath]; ok {
		t.Error("draft of unpublished item is public")
	}
}

func stateOf(items []ItemSummary, path string) State {
	for _, it := range items {
		if it.Path == path {
			return it.State
		}
	}
	return "?"
}

// 4.4: Published ignores each non-published state, other items untouched.
func TestPublishedIgnoresDraftReviewAndUnpublished(t *testing.T) {
	e := newAuthoring(t)
	base := publishedPaths(t, e.s)
	if _, ok := base["lessons/primeira-licao.md"]; !ok {
		t.Fatal("fixture lacks lesson")
	}
	assertSame := func(name string, skip string) {
		t.Helper()
		got := publishedPaths(t, e.s)
		for p, body := range base {
			if p == skip {
				if _, ok := got[p]; ok {
					t.Errorf("%s: %s is public", name, p)
				}
				continue
			}
			if got[p] != body {
				t.Errorf("%s: %s changed", name, p)
			}
		}
		for p := range got {
			if _, ok := base[p]; !ok {
				t.Errorf("%s: unexpected public %s", name, p)
			}
		}
	}
	// Draft over a published item and a brand-new draft item.
	e.save(t, lessonPath, "draft text", ptr(e.latestID(t, lessonPath)))
	e.save(t, "lessons/inedita.md", "novo", nil)
	assertSame("draft", "")
	// In review.
	e.step(t, func(tx *Tx) (Version, error) { return tx.Submit(e.ctx, lessonPath) })
	e.step(t, func(tx *Tx) (Version, error) { return tx.Submit(e.ctx, "lessons/inedita.md") })
	assertSame("in_review", "")
	// Returned.
	e.step(t, func(tx *Tx) (Version, error) { return tx.Return(e.ctx, lessonPath, "ajustar") })
	assertSame("returned", "")
	// Unpublished.
	if err := e.tx(t, func(tx *Tx) error { return tx.Unpublish(e.ctx, lessonPath) }); err != nil {
		t.Fatal(err)
	}
	assertSame("unpublished", lessonPath)
}

func TestRestoreCreatesDraftAndNeverPublishes(t *testing.T) {
	e := newAuthoring(t)
	orig := publishedPaths(t, e.s)[lessonPath]
	seedID := e.latestID(t, lessonPath)
	e.save(t, lessonPath, "novo texto", ptr(seedID))
	e.step(t, func(tx *Tx) (Version, error) { return tx.Submit(e.ctx, lessonPath) })
	e.step(t, func(tx *Tx) (Version, error) { return tx.Publish(e.ctx, lessonPath) })
	pub := publishedPaths(t, e.s)[lessonPath]
	if pub != "novo texto" {
		t.Fatalf("setup: public = %q", pub)
	}

	r := e.step(t, func(tx *Tx) (Version, error) {
		return tx.Restore(e.ctx, e.actor, lessonPath, seedID, e.latestID(t, lessonPath))
	})
	if r.State != StateDraft || r.Body != orig || !strings.Contains(r.Note, "restaurada") {
		t.Errorf("restored = %+v", r)
	}
	if got := publishedPaths(t, e.s)[lessonPath]; got != "novo texto" {
		t.Errorf("restore changed public text to %q", got)
	}
	// Stale base and unknown version are refused.
	err := e.tx(t, func(tx *Tx) error { _, err := tx.Restore(e.ctx, e.actor, lessonPath, seedID, seedID); return err })
	if !errors.Is(err, ErrConflict) {
		t.Errorf("restore with stale base err = %v", err)
	}
	err = e.tx(t, func(tx *Tx) error { _, err := tx.Restore(e.ctx, e.actor, lessonPath, 999999, r.ID); return err })
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("restore unknown version err = %v", err)
	}
}

func TestHistoryAndCompare(t *testing.T) {
	e := newAuthoring(t)
	seedID := e.latestID(t, lessonPath)
	d := e.save(t, lessonPath, "linha 1\nlinha 2\n", ptr(seedID))
	h, err := e.s.History(e.ctx, lessonPath)
	if err != nil || len(h) != 2 {
		t.Fatalf("History = %v, %v", h, err)
	}
	if h[0].ID != d.ID || h[0].AuthorID == nil || h[0].Channel != "session" || h[0].CreatedAt.IsZero() || h[1].Origin != "seed" || h[1].AuthorID != nil {
		t.Errorf("history = %+v", h)
	}
	c, err := e.s.Compare(e.ctx, lessonPath, d.ID, d.ID)
	if err != nil || c.Changed() {
		t.Errorf("same version compare = %+v, %v", c, err)
	}
	c, err = e.s.Compare(e.ctx, lessonPath, seedID, d.ID)
	if err != nil || !c.Changed() || c.From.ID != seedID || c.To.ID != d.ID {
		t.Fatalf("compare = %+v, %v", c, err)
	}
	added := 0
	for _, l := range c.Lines {
		if l.Op == DiffAdded {
			added++
		}
	}
	if added != 2 {
		t.Errorf("added lines = %d; lines = %v", added, c.Lines)
	}
	if _, err := e.s.Compare(e.ctx, lessonPath, seedID, 999999); !errors.Is(err, ErrNotFound) {
		t.Errorf("compare unknown err = %v", err)
	}
	if _, err := e.s.History(e.ctx, "lessons/nada.md"); !errors.Is(err, ErrNotFound) {
		t.Errorf("history unknown item err = %v", err)
	}
}

// A transaction that fails after a write leaves nothing behind.
func TestWithTxRollsBack(t *testing.T) {
	e := newAuthoring(t)
	boom := errors.New("boom")
	err := e.tx(t, func(tx *Tx) error {
		if _, err := tx.SaveDraft(e.ctx, e.actor, "lessons/rollback.md", "x", nil); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if _, err := e.s.History(e.ctx, "lessons/rollback.md"); !errors.Is(err, ErrNotFound) {
		t.Errorf("rolled back item exists: %v", err)
	}
}

// Replace after authoring keeps working: a draft is not a decided version and
// the published pointer stays the only thing the public sees.
func TestReplaceIgnoresDraftsAndKeepsOnePublished(t *testing.T) {
	e := newAuthoring(t)
	dir := copyFixture(t)
	e.save(t, lessonPath, "rascunho que não é a lição", ptr(e.latestID(t, lessonPath)))
	e.save(t, "lessons/so-rascunho.md", "x", nil)
	report, err := e.s.Replace(e.ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Unchanged == 0 || report.Changed != 0 || report.Unpublished != 0 {
		t.Errorf("report = %+v", report)
	}
	h, _ := e.s.History(e.ctx, lessonPath)
	published := 0
	for _, v := range h {
		if v.State == StatePublished {
			published++
		}
	}
	if published != 1 {
		t.Errorf("published versions = %d", published)
	}
}
