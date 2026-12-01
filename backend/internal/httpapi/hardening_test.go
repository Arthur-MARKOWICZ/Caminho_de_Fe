package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/auth"
	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/contenttest"
	"caminho-de-fe/backend/internal/db"
	"caminho-de-fe/backend/internal/db/dbtest"
)

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestRecoverPanicReturns500JSON(t *testing.T) {
	rt, a := openHardeningRuntime(t)
	h := NewRouterWith(rt, a, "", RouterOptions{Logger: quietLogger(), MountPanicRoute: true})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/__test/panic", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
	}
	var got Error
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Error != "internal_error" {
		t.Errorf("error = %q, want internal_error", got.Error)
	}
	// Processo continua: outra rota ainda responde.
	ok := httptest.NewRecorder()
	h.ServeHTTP(ok, httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil))
	if ok.Code != http.StatusOK {
		t.Fatalf("after panic catalog = %d", ok.Code)
	}
}

func TestSecurityHeadersOnAPIAndSPA(t *testing.T) {
	webDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<!doctype html><title>ok</title>"), 0o644); err != nil {
		t.Fatal(err)
	}
	rt, a := openHardeningRuntime(t)
	h := NewRouterWith(rt, a, webDir, RouterOptions{Logger: quietLogger()})

	assertSecurity := func(t *testing.T, path string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		hdr := rec.Header()
		if csp := hdr.Get("Content-Security-Policy"); csp == "" || strings.Contains(csp, "unsafe-eval") {
			t.Errorf("%s CSP = %q", path, csp)
		}
		if hdr.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s nosniff missing", path)
		}
		if hdr.Get("Referrer-Policy") == "" {
			t.Errorf("%s Referrer-Policy missing", path)
		}
		if hdr.Get("Permissions-Policy") == "" {
			t.Errorf("%s Permissions-Policy missing", path)
		}
		if hdr.Get("X-Frame-Options") != "DENY" {
			t.Errorf("%s X-Frame-Options = %q", path, hdr.Get("X-Frame-Options"))
		}
		if hdr.Get("Strict-Transport-Security") != "" {
			t.Errorf("%s must not set HSTS", path)
		}
		return rec
	}
	assertSecurity(t, "/api/v1/catalog")
	assertSecurity(t, "/")
}

func TestAccessLogOmitsPII(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	rt, a := openHardeningRuntime(t)
	h := NewRouterWith(rt, a, "", RouterOptions{Logger: logger})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil)
	req.Header.Set("Cookie", "session=segredo-token")
	req.Header.Set("Authorization", "Bearer token-secreto")
	req.RemoteAddr = "203.0.113.50:12345"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	line := buf.String()
	for _, want := range []string{`"method":"GET"`, `"status":200`, `"duration_ms":`} {
		if !strings.Contains(line, want) {
			t.Errorf("log missing %s: %s", want, line)
		}
	}
	if !strings.Contains(line, `"path":`) {
		t.Errorf("log missing path: %s", line)
	}
	for _, bad := range []string{"203.0.113.50", "segredo-token", "token-secreto", "Cookie", "Authorization", "@", "password"} {
		if strings.Contains(line, bad) {
			t.Errorf("log contains PII/sensitive %q: %s", bad, line)
		}
	}
}

func TestMutateIPRateLimitAndExistingLimitsRemain(t *testing.T) {
	t.Run("burst genérico", func(t *testing.T) {
		rg := newAuthRig(t, auth.Config{})
		rg.a.Limits.MutateIP = auth.NewMemoryLimiter(1, time.Hour)
		if rec := rg.do("POST", "/api/v1/auth/login", `{"email":"a@example.com","password":"senha longa 1"}`, nil); rec.Code == http.StatusTooManyRequests && rec.errCode(t) != "rate_limited" {
			t.Fatalf("primeira mutação = %d %s", rec.Code, rec.Body)
		}
		if rec := rg.do("POST", "/api/v1/auth/login", `{"email":"b@example.com","password":"senha longa 1"}`, nil); rec.Code != http.StatusTooManyRequests || rec.errCode(t) != "rate_limited" {
			t.Fatalf("segunda mutação = %d %s; want 429", rec.Code, rec.Body)
		}
	})
	t.Run("admin compartilha MutateIP", func(t *testing.T) {
		c := newContentRig(t)
		c.a.Limits.MutateIP = auth.NewMemoryLimiter(1, time.Hour)
		_ = c.call(t, "PUT", "/item", newPath, SaveContentRequest{Body: fullLesson("A")})
		rec := c.call(t, "PUT", "/item", newPath, SaveContentRequest{Body: fullLesson("B")})
		if rec.Code != http.StatusTooManyRequests || rec.errCode(t) != "rate_limited" {
			t.Fatalf("admin burst = %d %s; want 429", rec.Code, rec.Body)
		}
	})
	t.Run("login próprio ainda limita", func(t *testing.T) {
		rg := newAuthRig(t, auth.Config{})
		rg.a.Limits.LoginIP = auth.NewMemoryLimiter(1, time.Hour)
		rg.do("POST", "/api/v1/auth/login", creds, nil)
		if rec := rg.do("POST", "/api/v1/auth/login", `{"email":"outro@example.com","password":"senha errada 12"}`, nil); rec.Code != 429 {
			t.Errorf("login IP = %d; want 429", rec.Code)
		}
	})
}

func TestBodyTooLargeLearnerAndAdmin(t *testing.T) {
	t.Run("activity 413", func(t *testing.T) {
		handler := newTestHandler(t)
		huge := `{"trailId":"` + strings.Repeat("x", maxJSONBody) + `","courseId":"c","moduleId":"m","lessonId":"l"}`
		req := httptest.NewRequest(http.MethodPut, "/api/v1/activity", strings.NewReader(huge))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d %s; want 413", rec.Code, rec.Body.String())
		}
		var got Error
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Error != bodyTooLarge {
			t.Errorf("error = %q, want %s", got.Error, bodyTooLarge)
		}
	})
	t.Run("admin content 413", func(t *testing.T) {
		c := newContentRig(t)
		// Corpo JSON maior que 1 MiB.
		body := `{"body":"` + strings.Repeat("a", maxContentBody) + `"}`
		rec := c.do("PUT", contentBase+"/item?path=lessons/nova-licao.md", body, bearer(c.admin))
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d %s; want 413", rec.Code, rec.Body)
		}
		if rec.errCode(t) != bodyTooLarge {
			t.Errorf("error = %q, want %s", rec.errCode(t), bodyTooLarge)
		}
	})
}

func TestHealthz(t *testing.T) {
	rt, a := openHardeningRuntime(t)
	t.Run("200 quando ping ok", func(t *testing.T) {
		h := NewRouterWith(rt, a, "", RouterOptions{Logger: quietLogger()})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("503 quando ping falha", func(t *testing.T) {
		h := NewRouterWith(rt, a, "", RouterOptions{
			Logger: quietLogger(),
			Ping:   func(context.Context) error { return errors.New("db down") },
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d %s; want 503", rec.Code, rec.Body.String())
		}
	})
}

func TestCacheControlAssetsIndexAndAPI(t *testing.T) {
	webDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(webDir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<!doctype html><title>spa</title>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "assets", "app-abc123.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	rt, a := openHardeningRuntime(t)
	h := NewRouterWith(rt, a, webDir, RouterOptions{Logger: quietLogger()})

	asset := httptest.NewRecorder()
	h.ServeHTTP(asset, httptest.NewRequest(http.MethodGet, "/assets/app-abc123.js", nil))
	if asset.Code != http.StatusOK {
		t.Fatalf("asset = %d", asset.Code)
	}
	if got := asset.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("asset Cache-Control = %q", got)
	}

	index := httptest.NewRecorder()
	h.ServeHTTP(index, httptest.NewRequest(http.MethodGet, "/index.html", nil))
	if index.Code != http.StatusOK {
		t.Fatalf("index = %d", index.Code)
	}
	if got := index.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("index Cache-Control = %q", got)
	}

	fallback := httptest.NewRecorder()
	h.ServeHTTP(fallback, httptest.NewRequest(http.MethodGet, "/trilha/qualquer", nil))
	if fallback.Code != http.StatusOK {
		t.Fatalf("fallback = %d", fallback.Code)
	}
	if got := fallback.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("fallback Cache-Control = %q", got)
	}

	api := httptest.NewRecorder()
	h.ServeHTTP(api, httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil))
	if api.Code != http.StatusOK {
		t.Fatalf("api = %d", api.Code)
	}
	if got := api.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("api Cache-Control = %q", got)
	}
}

func openHardeningRuntime(t *testing.T) (*contentruntime.Runtime, *auth.Auth) {
	t.Helper()
	rt, _, err := contenttest.Open(fixtureContentDir(t), dbtest.Config(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	q := db.New(rt.DB())
	a := auth.New(auth.NewService(q), auth.NewDBSessions(q), auth.Config{InsecureCookie: true})
	return rt, a
}
