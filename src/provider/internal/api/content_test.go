package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quanttide/qtdata-provider/internal/content"
)

func TestContentRoute(t *testing.T) {
	mux := http.NewServeMux()
	RegisterContentRoutes(mux, content.ContentJSON())

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/content", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}

	var payload struct {
		Version int `json:"version"`
		Recipes []struct {
			Slug      string   `json:"slug"`
			Name      string   `json:"name"`
			BelongsTo string   `json:"belongsTo"`
			Summary   string   `json:"summary"`
			Status    string   `json:"status"`
			Steps     []string `json:"steps"`
		} `json:"recipes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("payload is not valid JSON: %v", err)
	}
	if payload.Version != content.ContentVersion {
		t.Errorf("version = %d, want %d", payload.Version, content.ContentVersion)
	}
	if len(payload.Recipes) == 0 {
		t.Fatal("recipes is empty")
	}
	first := payload.Recipes[0]
	if first.Slug == "" || first.Name == "" || first.BelongsTo == "" || first.Summary == "" {
		t.Errorf("recipe meta incomplete: %+v", first)
	}
	if len(first.Steps) == 0 {
		t.Errorf("recipe %q has no steps", first.Slug)
	}
}
