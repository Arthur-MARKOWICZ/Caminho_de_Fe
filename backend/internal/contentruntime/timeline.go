package contentruntime

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var ErrInvalidTimeline = errors.New("invalid timeline")
var ErrTimelineEventNotFound = errors.New("timeline event not found")

// TimelineEventSummary is a timeline event without its explanation.
// Negative years are years before Christ; there is no year zero.
type TimelineEventSummary struct {
	ID          string
	Title       string
	Summary     string
	Year        int
	EndYear     *int
	Approximate bool
	DateLabel   string
}

// TimelineEvent is a timeline event with its Markdown explanation.
type TimelineEvent struct {
	TimelineEventSummary
	BodyMarkdown string
	Editorial    Editorial
	Related      []Related
}

type timeline struct {
	events []TimelineEvent // chronological
	byID   map[string]TimelineEvent
}

type timelineFrontmatter struct {
	editorialFrontmatter `yaml:",inline"`
	ID                   string   `yaml:"id"`
	Title                string   `yaml:"title"`
	Resumo               string   `yaml:"resumo"`
	Ano                  *int     `yaml:"ano"`
	AnoFim               *int     `yaml:"anoFim"`
	Aproximado           bool     `yaml:"aproximado"`
	Relacionados         []string `yaml:"relacionados"`
}

// loadTimeline reads content/timeline/*.md (optional directory) and returns
// the events in chronological order.
func loadTimeline(fsys fs.FS) (timeline, error) {
	dir := "timeline"
	tl := timeline{events: []TimelineEvent{}, byID: map[string]TimelineEvent{}}
	if _, err := fs.Stat(fsys, dir); errors.Is(err, fs.ErrNotExist) {
		return tl, nil
	} else if err != nil {
		return timeline{}, fmt.Errorf("%w: stat %s: %v", ErrInvalidTimeline, dir, err)
	}

	files, err := fs.Glob(fsys, path.Join(dir, "*.md"))
	if err != nil {
		return timeline{}, fmt.Errorf("%w: list %s: %v", ErrInvalidTimeline, dir, err)
	}
	sort.Strings(files)

	pathByID := make(map[string]string, len(files))
	for _, file := range files {
		event, err := parseTimelineFile(fsys, file)
		if err != nil {
			return timeline{}, fmt.Errorf("%w: %s: %w", ErrInvalidTimeline, file, err)
		}
		if prev, dup := pathByID[event.ID]; dup {
			return timeline{}, fmt.Errorf("%w: event id %q repeated in %s and %s", ErrInvalidTimeline, event.ID, prev, file)
		}
		pathByID[event.ID] = file
		tl.events = append(tl.events, event)
		tl.byID[event.ID] = event
	}

	sort.SliceStable(tl.events, func(i, j int) bool {
		return lessChronological(tl.events[i].TimelineEventSummary, tl.events[j].TimelineEventSummary)
	})
	return tl, nil
}

// lessChronological orders by start year, then single-year events before
// ranges, then by end year, then by identifier.
func lessChronological(a, b TimelineEventSummary) bool {
	if a.Year != b.Year {
		return a.Year < b.Year
	}
	if (a.EndYear == nil) != (b.EndYear == nil) {
		return a.EndYear == nil
	}
	if a.EndYear != nil && *a.EndYear != *b.EndYear {
		return *a.EndYear < *b.EndYear
	}
	return a.ID < b.ID
}

func parseTimelineFile(fsys fs.FS, file string) (TimelineEvent, error) {
	raw, err := fs.ReadFile(fsys, file)
	if err != nil {
		return TimelineEvent{}, err
	}
	fm, body, err := splitFrontmatter(raw)
	if err != nil {
		return TimelineEvent{}, err
	}
	var meta timelineFrontmatter
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return TimelineEvent{}, fmt.Errorf("frontmatter: %w", err)
	}

	switch {
	case meta.ID == "":
		return TimelineEvent{}, errors.New("frontmatter id is empty")
	case strings.TrimSpace(meta.Title) == "":
		return TimelineEvent{}, errors.New("frontmatter title is empty")
	case strings.TrimSpace(meta.Resumo) == "":
		return TimelineEvent{}, errors.New("frontmatter resumo is empty")
	case meta.Ano == nil:
		return TimelineEvent{}, errors.New("frontmatter ano is required")
	case *meta.Ano == 0:
		return TimelineEvent{}, errors.New("frontmatter ano must not be 0 (there is no year zero)")
	case meta.AnoFim != nil && *meta.AnoFim == 0:
		return TimelineEvent{}, errors.New("frontmatter anoFim must not be 0 (there is no year zero)")
	case meta.AnoFim != nil && *meta.AnoFim < *meta.Ano:
		return TimelineEvent{}, fmt.Errorf("frontmatter anoFim %d is before ano %d", *meta.AnoFim, *meta.Ano)
	case body == "":
		return TimelineEvent{}, errors.New("explanation body is empty")
	}
	if name := strings.TrimSuffix(path.Base(file), ".md"); name != meta.ID {
		return TimelineEvent{}, fmt.Errorf("file name %q differs from id %q", name, meta.ID)
	}
	editorial, err := parseEditorial(meta.editorialFrontmatter)
	if err != nil {
		return TimelineEvent{}, err
	}

	related, err := parseRelated(meta.Relacionados)
	if err != nil {
		return TimelineEvent{}, err
	}

	return TimelineEvent{
		Related: related,
		TimelineEventSummary: TimelineEventSummary{
			ID:          meta.ID,
			Title:       strings.TrimSpace(meta.Title),
			Summary:     strings.TrimSpace(meta.Resumo),
			Year:        *meta.Ano,
			EndYear:     meta.AnoFim,
			Approximate: meta.Aproximado,
			DateLabel:   dateLabel(*meta.Ano, meta.AnoFim, meta.Aproximado),
		},
		BodyMarkdown: body,
		Editorial:    editorial,
	}, nil
}

// dateLabel renders the display date: "313", "c. 30", "1545–1563",
// "63–37 a.C.", "4 a.C.–30 d.C.". Ranges use an en dash (U+2013).
func dateLabel(year int, endYear *int, approximate bool) string {
	var label string
	switch {
	case endYear == nil:
		label = yearText(year)
		if year < 0 {
			label += " a.C."
		}
	case year < 0 && *endYear > 0:
		label = yearText(year) + " a.C.–" + yearText(*endYear) + " d.C."
	default:
		label = yearText(year) + "–" + yearText(*endYear)
		if year < 0 {
			label += " a.C."
		}
	}
	if approximate {
		label = "c. " + label
	}
	return label
}

func yearText(year int) string {
	if year < 0 {
		year = -year
	}
	return strconv.Itoa(year)
}

// ListTimeline returns every event summary in chronological order.
func (r *Runtime) ListTimeline() []TimelineEventSummary {
	events := r.content().timeline.events
	out := make([]TimelineEventSummary, 0, len(events))
	for _, e := range events {
		out = append(out, e.TimelineEventSummary)
	}
	return out
}

// GetTimelineEvent returns one event with its explanation.
func (r *Runtime) GetTimelineEvent(id string) (TimelineEvent, error) {
	event, ok := r.content().timeline.byID[id]
	if !ok {
		return TimelineEvent{}, fmt.Errorf("get timeline event %s: %w", id, ErrTimelineEventNotFound)
	}
	return event, nil
}
