package httpapi

import (
	"errors"
	"net/http"

	"caminho-de-fe/backend/internal/contentruntime"

	"github.com/go-chi/chi/v5"
)

const timelineEventNotFound = "timeline_event_not_found"

func getTimeline(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		events := rt.ListTimeline()
		out := Timeline{Events: make([]TimelineEventSummary, 0, len(events))}
		for _, e := range events {
			out.Events = append(out.Events, toAPITimelineSummary(e))
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func getTimelineEvent(rt *contentruntime.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, err := rt.GetTimelineEvent(chi.URLParam(r, "id"))
		if errors.Is(err, contentruntime.ErrTimelineEventNotFound) {
			writeJSON(w, http.StatusNotFound, Error{Error: timelineEventNotFound})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, Error{Error: "internal_error"})
			return
		}
		s := toAPITimelineSummary(event.TimelineEventSummary)
		writeJSON(w, http.StatusOK, TimelineEvent{
			Id:           s.Id,
			Title:        s.Title,
			Summary:      s.Summary,
			Year:         s.Year,
			EndYear:      s.EndYear,
			Approximate:  s.Approximate,
			DateLabel:    s.DateLabel,
			BodyMarkdown: event.BodyMarkdown,
			Editorial:    toAPIEditorial(event.Editorial),
			Related:      toAPIRelated(event.Related),
		})
	}
}

func toAPITimelineSummary(e contentruntime.TimelineEventSummary) TimelineEventSummary {
	return TimelineEventSummary{
		Id:          e.ID,
		Title:       e.Title,
		Summary:     e.Summary,
		Year:        e.Year,
		EndYear:     e.EndYear,
		Approximate: e.Approximate,
		DateLabel:   e.DateLabel,
	}
}
