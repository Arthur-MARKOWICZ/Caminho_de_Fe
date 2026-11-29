package contentruntime

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/db/dbtest"
)

func timelineEventFile(id, title, resumo, dateYAML, body string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nresumo: " + resumo + "\nnatureza: interpretativa" +
		"\n" + dateYAML + "\n---\n\n" + body + "\n"
}

// timelineFixture writes events whose file order (a, b, c) differs from
// their chronological order (b, a, c).
func timelineFixture(t *testing.T) string {
	t.Helper()
	dir := basePackage(t)
	tl := filepath.Join(dir, "timeline")
	writeFileAt(t, filepath.Join(tl, "a-1054.md"), timelineEventFile("a-1054", "Evento 1054", "Resumo A.", "ano: 1054", "Explicação A."))
	writeFileAt(t, filepath.Join(tl, "b-menos-4.md"), timelineEventFile("b-menos-4", "Evento -4", "Resumo B.", "ano: -4\naproximado: true", "Explicação B."))
	writeFileAt(t, filepath.Join(tl, "c-1545-1563.md"), timelineEventFile("c-1545-1563", "Evento 1545", "Resumo C.", "ano: 1545\nanoFim: 1563", "Explicação C."))
	return dir
}

func intPtr(v int) *int { return &v }

func TestDateLabelCoversEachDateShape(t *testing.T) {
	cases := []struct {
		year        int
		endYear     *int
		approximate bool
		want        string
	}{
		{313, nil, false, "313"},
		{30, nil, true, "c. 30"},
		{1545, intPtr(1563), false, "1545–1563"},
		{-4, nil, true, "c. 4 a.C."},
		{-63, intPtr(-37), false, "63–37 a.C."},
		{-4, intPtr(30), false, "4 a.C.–30 d.C."},
	}
	for _, tc := range cases {
		if got := dateLabel(tc.year, tc.endYear, tc.approximate); got != tc.want {
			t.Errorf("dateLabel(%d, %v, %v) = %q, want %q", tc.year, tc.endYear, tc.approximate, got, tc.want)
		}
	}
	if !strings.Contains(dateLabel(1545, intPtr(1563), false), "–") {
		t.Error("range label does not use an en dash")
	}
}

func TestListTimelineReturnsChronologicalOrderWithLabels(t *testing.T) {
	rt := mustLoad(t, timelineFixture(t))
	events := rt.ListTimeline()

	wantIDs := []string{"b-menos-4", "a-1054", "c-1545-1563"}
	wantLabels := []string{"c. 4 a.C.", "1054", "1545–1563"}
	if len(events) != len(wantIDs) {
		t.Fatalf("got %d events, want %d", len(events), len(wantIDs))
	}
	for i, e := range events {
		if e.ID != wantIDs[i] || e.DateLabel != wantLabels[i] {
			t.Errorf("event %d = %s %q, want %s %q", i, e.ID, e.DateLabel, wantIDs[i], wantLabels[i])
		}
	}
	if !events[0].Approximate || events[1].Approximate {
		t.Errorf("approximate flags = %v, %v; want true, false", events[0].Approximate, events[1].Approximate)
	}
	if events[1].EndYear != nil || events[2].EndYear == nil || *events[2].EndYear != 1563 {
		t.Errorf("end years = %v, %v; want nil, 1563", events[1].EndYear, events[2].EndYear)
	}

	for _, s := range events {
		full, err := rt.GetTimelineEvent(s.ID)
		if err != nil {
			t.Fatalf("GetTimelineEvent(%s): %v", s.ID, err)
		}
		if full.BodyMarkdown == "" || full.Title != s.Title || full.DateLabel != s.DateLabel {
			t.Errorf("GetTimelineEvent(%s) = %+v", s.ID, full)
		}
	}
}

func TestSingleYearEventPrecedesRangeStartingSameYear(t *testing.T) {
	dir := basePackage(t)
	tl := filepath.Join(dir, "timeline")
	writeFileAt(t, filepath.Join(tl, "a.md"), timelineEventFile("a", "Intervalo", "R.", "ano: 1545\nanoFim: 1563", "X."))
	writeFileAt(t, filepath.Join(tl, "b.md"), timelineEventFile("b", "Pontual", "R.", "ano: 1545", "X."))
	writeFileAt(t, filepath.Join(tl, "c.md"), timelineEventFile("c", "Intervalo curto", "R.", "ano: 1545\nanoFim: 1550", "X."))

	events := mustLoad(t, dir).ListTimeline()
	got := []string{events[0].ID, events[1].ID, events[2].ID}
	if strings.Join(got, ",") != "b,c,a" {
		t.Fatalf("order = %v, want [b c a]", got)
	}
}

func TestGetTimelineEventUnknownReturnsNotFound(t *testing.T) {
	rt := mustLoad(t, timelineFixture(t))
	if _, err := rt.GetTimelineEvent("inexistente"); !errors.Is(err, ErrTimelineEventNotFound) {
		t.Fatalf("err = %v, want ErrTimelineEventNotFound", err)
	}
}

func TestLoadRejectsInconsistentTimeline(t *testing.T) {
	cases := []struct {
		name string
		file string
		body string
	}{
		{"missing year", "x.md", timelineEventFile("x", "X", "R.", "", "Texto.")},
		{"year zero", "x.md", timelineEventFile("x", "X", "R.", "ano: 0", "Texto.")},
		{"end year zero", "x.md", timelineEventFile("x", "X", "R.", "ano: -5\nanoFim: 0", "Texto.")},
		{"end year before start", "x.md", timelineEventFile("x", "X", "R.", "ano: 1563\nanoFim: 1545", "Texto.")},
		{"non-integer year", "x.md", timelineEventFile("x", "X", "R.", `ano: "c. 30"`, "Texto.")},
		{"empty title", "x.md", timelineEventFile("x", `""`, "R.", "ano: 313", "Texto.")},
		{"empty summary", "x.md", timelineEventFile("x", "X", `""`, "ano: 313", "Texto.")},
		{"empty body", "x.md", timelineEventFile("x", "X", "R.", "ano: 313", "")},
		{"file name differs from id", "trento.md", timelineEventFile("concilio-de-trento", "X", "R.", "ano: 1545", "Texto.")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := basePackage(t)
			writeFileAt(t, filepath.Join(dir, "timeline", tc.file), tc.body)
			assertTimelineLoadFails(t, dir)
		})
	}
	// A repeated id needs two files with the same name in a flat directory,
	// which the file system forbids; the second file always trips the
	// "file name differs from id" case above.
}

func assertTimelineLoadFails(t *testing.T, dir string) {
	t.Helper()
	rt, err := Load(dir, dbtest.Config(t))
	if err == nil {
		_ = rt.Close()
		t.Fatal("Load succeeded, want error")
	}
	if !errors.Is(err, ErrInvalidTimeline) {
		t.Fatalf("err = %v, want ErrInvalidTimeline", err)
	}
}

func TestApproximateDefaultsToFalse(t *testing.T) {
	dir := basePackage(t)
	writeFileAt(t, filepath.Join(dir, "timeline", "x.md"), timelineEventFile("x", "X", "R.", "ano: 313", "Texto."))
	events := mustLoad(t, dir).ListTimeline()
	if len(events) != 1 || events[0].Approximate {
		t.Fatalf("events = %+v, want one non-approximate event", events)
	}
}

func TestPackageWithoutTimelineLoadsEmpty(t *testing.T) {
	events := mustLoad(t, basePackage(t)).ListTimeline()
	if events == nil || len(events) != 0 {
		t.Fatalf("events = %#v, want empty non-nil slice", events)
	}
}

func TestReadingTimelineLeavesProgressUnchanged(t *testing.T) {
	rt := mustLoad(t, timelineFixture(t))
	if err := rt.CompleteLesson(ctx, testLearner(t, rt), "l1"); err != nil {
		t.Fatal(err)
	}
	before, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}

	_ = rt.ListTimeline()
	if _, err := rt.GetTimelineEvent("a-1054"); err != nil {
		t.Fatal(err)
	}

	after, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(before.CompletedLessonIDs, ",") != strings.Join(after.CompletedLessonIDs, ",") ||
		(before.LastActivity == nil) != (after.LastActivity == nil) {
		t.Fatalf("progress changed: before %+v after %+v", before, after)
	}
}
