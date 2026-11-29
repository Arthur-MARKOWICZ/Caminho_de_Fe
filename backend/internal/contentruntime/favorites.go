package contentruntime

import (
	"context"
	"errors"
	"fmt"
	"time"

	"caminho-de-fe/backend/internal/db"
)

var (
	ErrInvalidFavoriteKind    = errors.New("invalid favorite kind")
	ErrFavoriteTargetNotFound = errors.New("favorite target not found")
)

type FavoriteKind string

const (
	FavoriteLesson   FavoriteKind = "lesson"
	FavoriteLibrary  FavoriteKind = "library"
	FavoriteGlossary FavoriteKind = "glossary"
	FavoriteTimeline FavoriteKind = "timeline"
)

func (k FavoriteKind) valid() bool {
	switch k {
	case FavoriteLesson, FavoriteLibrary, FavoriteGlossary, FavoriteTimeline:
		return true
	}
	return false
}

// Favorite is a stored favorite resolved against the loaded package.
// When the item is no longer in the package, Available is false and Title is
// empty. LessonPath is the first catalog path of a favorited lesson, or nil
// when the lesson is not listed in the catalog.
type Favorite struct {
	Kind       FavoriteKind
	ID         string
	Title      string
	Available  bool
	AddedAt    string
	LessonPath *ActivityPath
}

// favoriteTimeFormat is RFC 3339 with fixed-width microseconds, so stored
// timestamps sort lexically in the order they were added.
const favoriteTimeFormat = "2006-01-02T15:04:05.000000Z07:00"

// AddFavorite favorites an item of the loaded package. Favoriting an item that
// is already a favorite keeps the original favorite.
func (r *Runtime) AddFavorite(ctx context.Context, learner LearnerID, kind FavoriteKind, id string) error {
	if !kind.valid() {
		return fmt.Errorf("add favorite %s/%s: %w", kind, id, ErrInvalidFavoriteKind)
	}
	if _, ok := r.content().favoriteTitle(kind, id); !ok {
		return fmt.Errorf("add favorite %s/%s: %w", kind, id, ErrFavoriteTargetNotFound)
	}
	if err := r.queries.InsertFavorite(ctx, db.InsertFavoriteParams{
		LearnerID: learner.uuid(),
		Kind:      string(kind),
		ItemID:    id,
		AddedAt:   time.Now().UTC().Truncate(time.Microsecond),
	}); err != nil {
		return fmt.Errorf("add favorite %s/%s: %w", kind, id, err)
	}
	return nil
}

// RemoveFavorite unfavorites an item. The item does not need to exist in the
// package, so unavailable favorites can be removed.
func (r *Runtime) RemoveFavorite(ctx context.Context, learner LearnerID, kind FavoriteKind, id string) error {
	if !kind.valid() {
		return fmt.Errorf("remove favorite %s/%s: %w", kind, id, ErrInvalidFavoriteKind)
	}
	if err := r.queries.DeleteFavorite(ctx, db.DeleteFavoriteParams{LearnerID: learner.uuid(), Kind: string(kind), ItemID: id}); err != nil {
		return fmt.Errorf("remove favorite %s/%s: %w", kind, id, err)
	}
	return nil
}

// ListFavorites returns favorites newest first, resolved against the package.
func (r *Runtime) ListFavorites(ctx context.Context, learner LearnerID) ([]Favorite, error) {
	rows, err := r.queries.ListFavorites(ctx, learner.uuid())
	if err != nil {
		return nil, fmt.Errorf("list favorites: %w", err)
	}
	p := r.content()
	favorites := make([]Favorite, 0, len(rows))
	for _, row := range rows {
		fav := Favorite{Kind: FavoriteKind(row.Kind), ID: row.ItemID, AddedAt: row.AddedAt.UTC().Format(favoriteTimeFormat)}
		fav.Title, fav.Available = p.favoriteTitle(fav.Kind, fav.ID)
		if fav.Available && fav.Kind == FavoriteLesson {
			fav.LessonPath = p.firstLessonPath(fav.ID)
		}
		favorites = append(favorites, fav)
	}
	return favorites, nil
}

func (p *Package) favoriteTitle(kind FavoriteKind, id string) (string, bool) {
	switch kind {
	case FavoriteLesson:
		lesson, ok := p.lessons[id]
		return lesson.Title, ok
	case FavoriteLibrary:
		entry, ok := p.library.byID[id]
		return entry.Title, ok
	case FavoriteTimeline:
		event, ok := p.timeline.byID[id]
		return event.Title, ok
	case FavoriteGlossary:
		for _, term := range p.glossary {
			if term.ID == id {
				return term.Term, true
			}
		}
	}
	return "", false
}

// firstLessonPath is the first catalog path, in catalog order, that lists the lesson.
func (p *Package) firstLessonPath(lessonID string) *ActivityPath {
	for _, trail := range p.catalog.Trails {
		for _, course := range trail.Courses {
			for _, module := range course.Modules {
				for _, lesson := range module.Lessons {
					if lesson.ID == lessonID {
						return &ActivityPath{TrailID: trail.ID, CourseID: course.ID, ModuleID: module.ID, LessonID: lessonID}
					}
				}
			}
		}
	}
	return nil
}
