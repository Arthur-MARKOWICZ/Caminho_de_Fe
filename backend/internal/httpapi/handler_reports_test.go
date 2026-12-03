package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/db"
)

const reportBody = `{"kind":"lesson","id":"primeira-licao","problem":"typo","body":"Falta um acento.","email":"leitor@example.com"}`

func TestSubmitReportStatusesAndStorage(t *testing.T) {
	rt, a := openHardeningRuntime(t)
	a.Limits.ReportIP = nil
	handler := NewRouterWith(rt, a, "", RouterOptions{Logger: quietLogger()})

	acc, err := a.Service.Register(bg, "aprendiz@example.com", "senha longa 123")
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := a.Sessions.Issue(bg, acc.ID, "teste")
	if err != nil {
		t.Fatal(err)
	}

	post := func(body, bearer string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/reports", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	cases := []struct {
		name, body, bearer string
		status             int
		code               string
	}{
		{"anonymous", reportBody, "", http.StatusCreated, ""},
		{"with session", reportBody, token, http.StatusCreated, ""},
		{"no email", `{"kind":"quiz","id":"primeira-licao","problem":"other","body":"x"}`, "", http.StatusCreated, ""},
		{"malformed json", `{`, "", http.StatusBadRequest, invalidReport},
		{"empty text", `{"kind":"lesson","id":"primeira-licao","problem":"typo","body":" "}`, "", http.StatusBadRequest, invalidReport},
		{"invalid problem", `{"kind":"lesson","id":"primeira-licao","problem":"x","body":"x"}`, "", http.StatusBadRequest, invalidReport},
		{"invalid email", `{"kind":"lesson","id":"primeira-licao","problem":"typo","body":"x","email":"ruim"}`, "", http.StatusBadRequest, invalidReport},
		{"unknown target", `{"kind":"lesson","id":"nao-existe","problem":"typo","body":"x"}`, "", http.StatusNotFound, reportTargetNotFound},
		{"too large", `{"kind":"lesson","id":"primeira-licao","problem":"typo","body":"` + strings.Repeat("a", 9<<10) + `"}`, "", http.StatusRequestEntityTooLarge, bodyTooLarge},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := post(c.body, c.bearer)
			if rec.Code != c.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, c.status, rec.Body.String())
			}
			if c.code != "" {
				if got := decode[Error](t, rec).Error; got != c.code {
					t.Errorf("error = %q, want %q", got, c.code)
				}
			} else if rec.Body.Len() != 0 || strings.Contains(rec.Body.String(), "leitor@example.com") {
				t.Errorf("body = %q, want empty (no e-mail echoed)", rec.Body.String())
			}
		})
	}

	rows, err := db.New(rt.DB()).ListContentReports(bg, db.ListContentReportsParams{Limit: 100})
	if err != nil || len(rows) != 3 {
		t.Fatalf("stored = %d, %v; want 3", len(rows), err)
	}
	// Do mais novo para o mais antigo: sem e-mail, com sessão, anônimo.
	if rows[2].LearnerID.Valid || rows[2].ContactEmail.String != "leitor@example.com" {
		t.Errorf("anonymous row = %+v", rows[2])
	}
	if !rows[1].LearnerID.Valid || rows[1].LearnerID.UUID != acc.ID {
		t.Errorf("session row learner = %+v, want %s", rows[1].LearnerID, acc.ID)
	}
}

func TestSubmitReportRateLimitedPerIP(t *testing.T) {
	rt, a := openHardeningRuntime(t)
	a.Limits.ReportIP = auth.NewMemoryLimiter(1, time.Hour)
	handler := NewRouterWith(rt, a, "", RouterOptions{Logger: quietLogger()})

	rec := serve(t, handler, http.MethodPost, "/api/v1/reports", reportBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("first = %d %s", rec.Code, rec.Body.String())
	}
	rec = serve(t, handler, http.MethodPost, "/api/v1/reports", reportBody)
	if rec.Code != http.StatusTooManyRequests || decode[Error](t, rec).Error != rateLimited {
		t.Fatalf("second = %d %s; want 429 rate_limited", rec.Code, rec.Body.String())
	}
	if rows, err := db.New(rt.DB()).ListContentReports(bg, db.ListContentReportsParams{Limit: 100}); err != nil || len(rows) != 1 {
		t.Fatalf("stored = %d, %v; want 1", len(rows), err)
	}
}
