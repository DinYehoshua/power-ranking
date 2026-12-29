package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	srv, err := newServer()
	if err != nil {
		t.Fatalf("newServer: %v", err)
	}
	return srv.routes()
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHome(t *testing.T) {
	rec := get(t, testHandler(t), "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Power Ranking", "Official Ranking", "Conflicts", "Users' Ranking", `loading="lazy"`} {
		if !strings.Contains(body, want) {
			t.Errorf("home body missing %q", want)
		}
	}
}

func TestHealthz(t *testing.T) {
	rec := get(t, testHandler(t), "/healthz")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "ok" {
		t.Fatalf("GET /healthz = %d %q, want 200 ok", rec.Code, rec.Body.String())
	}
}

func TestVersion(t *testing.T) {
	rec := get(t, testHandler(t), "/version")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != version {
		t.Fatalf("GET /version = %d %q, want 200 %q", rec.Code, rec.Body.String(), version)
	}
}

func TestNotFoundStyled(t *testing.T) {
	rec := get(t, testHandler(t), "/no-such-page")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /no-such-page = %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "off the map") {
		t.Errorf("404 body is not the styled page: %q", rec.Body.String())
	}
}

func TestFlagDerivativeServedWithImmutableCache(t *testing.T) {
	rec := get(t, testHandler(t), "/static/flags/il-480.webp")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET flag = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/webp" {
		t.Errorf("Content-Type = %q, want image/webp", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("Cache-Control = %q, want immutable", cc)
	}
	if rec.Body.Len() == 0 {
		t.Error("flag body is empty")
	}
}

func TestThumbnailFallback(t *testing.T) {
	// Whether or not thumbnails are committed yet, the thumbnail URL must
	// serve an image (the real thumbnail, or the 480px fallback).
	rec := get(t, testHandler(t), "/static/flags/il-240.webp")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET thumbnail = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/webp" {
		t.Errorf("Content-Type = %q, want image/webp", ct)
	}
}

func TestCSSServed(t *testing.T) {
	rec := get(t, testHandler(t), "/static/css/app.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET css = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/css") {
		t.Errorf("Content-Type = %q, want text/css", ct)
	}
}

func TestStaticTraversalBlocked(t *testing.T) {
	rec := get(t, testHandler(t), "/static/../main.go")
	if rec.Code == http.StatusOK {
		t.Fatal("path traversal served a file")
	}
}
