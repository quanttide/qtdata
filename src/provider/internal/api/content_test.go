package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quanttide/qtdata-provider/internal/content"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// 测试用假数据：字段形状照契约，值一律是编的，不拿线上配方当夹具。
const sampleContent = `[{"slug":"demo-a","name":"示例配方 A","belongsTo":"demo-group 示例分组","summary":"示例摘要。","status":"wip","steps":["步骤一：示例"]}]`

func newContentStore(t *testing.T) store.Store {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestContentRoute(t *testing.T) {
	st := newContentStore(t)
	if err := st.Put(content.Collection, content.RecipesID, []byte(sampleContent)); err != nil {
		t.Fatalf("Put: %v", err)
	}

	mux := http.NewServeMux()
	RegisterContentRoutes(mux, st)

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
		t.Fatalf("payload 不是合法 JSON: %v", err)
	}
	if payload.Version != content.ContentVersion {
		t.Errorf("version = %d, want %d", payload.Version, content.ContentVersion)
	}
	if len(payload.Recipes) != 1 || payload.Recipes[0].Slug != "demo-a" {
		t.Fatalf("recipes = %+v", payload.Recipes)
	}
	if len(payload.Recipes[0].Steps) == 0 {
		t.Error("steps 不能为空")
	}
}

// 持久层没有内容时回 503，不拿空列表冒充「零条配方」。
func TestContentRouteMissing(t *testing.T) {
	mux := http.NewServeMux()
	RegisterContentRoutes(mux, newContentStore(t))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/content", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

// 上线一条配方 = 改持久层数据，已起的服务立刻能读到，不用重启。
func TestContentFollowsStore(t *testing.T) {
	st := newContentStore(t)
	if err := st.Put(content.Collection, content.RecipesID, []byte(`[{"slug":"demo-a","status":"live","steps":["x"]}]`)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	mux := http.NewServeMux()
	RegisterContentRoutes(mux, st)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/content", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	if err := st.Put(content.Collection, content.RecipesID, []byte(`[{"slug":"demo-a","status":"live","steps":["x"]},{"slug":"demo-b","status":"live","steps":["y"]}]`)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/content", nil))

	var payload struct {
		Recipes []struct {
			Slug string `json:"slug"`
		} `json:"recipes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("payload 不是合法 JSON: %v", err)
	}
	if len(payload.Recipes) != 2 {
		t.Fatalf("新加的配方没读到：%+v", payload.Recipes)
	}
}
