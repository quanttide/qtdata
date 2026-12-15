package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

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

// newFakeIdentity 起假身份云：Bearer good-token 放行，其余一律 401。
func newFakeIdentity(t *testing.T) *identity.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/userinfo" {
			http.NotFound(w, r)
			return
		}
		switch r.Header.Get("Authorization") {
		case "Bearer good-token":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"sub":"sub-1","username":"示例用户"}`))
			return
		case "Bearer revoked":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"token_revoked"}`))
			return
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
			return
		}
	}))
	t.Cleanup(srv.Close)
	return identity.New(srv.URL)
}

// newContentMux 起内容端点：身份云用假上游（newFakeIdentity）。
func newContentMux(t *testing.T, st store.Store) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	RegisterContentRoutes(mux, st, newFakeIdentity(t))
	return mux
}

// putRecipes 发一次 PUT /recipes；token 为空则不带 Authorization 头。
func putRecipes(t *testing.T, h http.Handler, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/recipes", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestContentRoute(t *testing.T) {
	st := newContentStore(t)
	if err := st.Put(content.Collection, content.RecipesID, []byte(sampleContent)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	h := newContentMux(t, st)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/recipes/", nil))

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
	h := newContentMux(t, newContentStore(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/recipes/", nil))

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
	h := newContentMux(t, st)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/recipes/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	if err := st.Put(content.Collection, content.RecipesID, []byte(`[{"slug":"demo-a","status":"live","steps":["x"]},{"slug":"demo-b","status":"live","steps":["y"]}]`)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/recipes/", nil))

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

// compactJSON 压掉空白再比：file 驱动读回会重新排版，比的是内容不是字节。
func compactJSON(t *testing.T, raw []byte) string {
	t.Helper()
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		t.Fatalf("不是合法 JSON: %v", err)
	}
	return buf.String()
}

// 导出的应是持久层里那份内容：取底稿、做核对都靠它。
func TestContentRecipesExport(t *testing.T) {
	st := newContentStore(t)
	if err := st.Put(content.Collection, content.RecipesID, []byte(sampleContent)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	h := newContentMux(t, st)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/recipes", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if compactJSON(t, rec.Body.Bytes()) != compactJSON(t, []byte(sampleContent)) {
		t.Fatalf("导出的不是持久层那份：\n得到 %s", rec.Body.String())
	}
}

func TestContentRecipesExportMissing(t *testing.T) {
	h := newContentMux(t, newContentStore(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/recipes", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

// 写入要身份云 Bearer：没 token、假 token 一律 401，注册表不动。
func TestContentRecipesReplaceRequiresIdentity(t *testing.T) {
	st := newContentStore(t)
	if err := st.Put(content.Collection, content.RecipesID, []byte(sampleContent)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	h := newContentMux(t, st)

	for name, token := range map[string]string{"没带 token": "", "假 token": "Bearer bad-token"} {
		rec := putRecipes(t, h, `[{"slug":"demo-b","status":"live","steps":["x"]}]`, token)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s 应 401，实得 %d: %s", name, rec.Code, rec.Body.String())
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/recipes", nil))
	if compactJSON(t, rec.Body.Bytes()) != compactJSON(t, []byte(sampleContent)) {
		t.Fatalf("被拒的请求不该碰持久层：%s", rec.Body.String())
	}
}

func TestContentRecipesReplaceMapsRevokedToken(t *testing.T) {
	st := newContentStore(t)
	h := newContentMux(t, st)

	rec := putRecipes(t, h, `[{"slug":"demo-b","status":"live","steps":["x"]}]`, "Bearer revoked")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Error.Code != "token_revoked" {
		t.Fatalf("code = %q, want token_revoked", payload.Error.Code)
	}
	if got := rec.Header().Get("WWW-Authenticate"); !strings.Contains(got, `error="invalid_token"`) {
		t.Fatalf("WWW-Authenticate = %q", got)
	}
}

// 整体替换：写进去后导出与下发立刻是新内容，不发版、不重启。
func TestContentRecipesReplace(t *testing.T) {
	st := newContentStore(t)
	if err := st.Put(content.Collection, content.RecipesID, []byte(sampleContent)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	h := newContentMux(t, st)

	body := `[{"slug":"demo-b","name":"示例配方 B","status":"live","steps":["步骤一：示例"]}]`
	rec := putRecipes(t, h, body, "Bearer good-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var done struct {
		Count int      `json:"count"`
		Slugs []string `json:"slugs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &done); err != nil {
		t.Fatalf("响应不是合法 JSON: %v", err)
	}
	if done.Count != 1 || len(done.Slugs) != 1 || done.Slugs[0] != "demo-b" {
		t.Fatalf("回执应报写入了几条：%+v", done)
	}

	exported := httptest.NewRecorder()
	h.ServeHTTP(exported, httptest.NewRequest(http.MethodGet, "/recipes", nil))
	if compactJSON(t, exported.Body.Bytes()) != compactJSON(t, []byte(body)) {
		t.Fatalf("导出的应是刚写入的那份：\n得到 %s", exported.Body.String())
	}

	payload := httptest.NewRecorder()
	h.ServeHTTP(payload, httptest.NewRequest(http.MethodGet, "/recipes/", nil))
	if !strings.Contains(compactJSON(t, payload.Body.Bytes()), `"slug":"demo-b"`) {
		t.Fatalf("下发载荷没读到新内容：%s", payload.Body.String())
	}
}

// 校验在写入之前：拒绝的请求不碰持久层，错误要说清是哪条配方。
func TestContentRecipesReplaceRejectsInvalid(t *testing.T) {
	st := newContentStore(t)
	if err := st.Put(content.Collection, content.RecipesID, []byte(sampleContent)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	h := newContentMux(t, st)

	cases := map[string]string{
		"不是数组":       `null`,
		"缺 slug":     `[{"status":"live","steps":["x"]}]`,
		"slug 重复":    `[{"slug":"demo-a","status":"live","steps":["x"]},{"slug":"demo-a","status":"wip","steps":["y"]}]`,
		"status 不合法": `[{"slug":"demo-a","status":"draft","steps":["x"]}]`,
		"缺 steps":    `[{"slug":"demo-a","status":"live"}]`,
		"验收 id 重复":   `[{"slug":"demo-a","status":"live","steps":["x"],"acceptance":[{"id":"a"},{"id":"a"}]}]`,
	}
	for name, body := range cases {
		rec := putRecipes(t, h, body, "Bearer good-token")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s 应 400，实得 %d: %s", name, rec.Code, rec.Body.String())
		}
	}

	exported := httptest.NewRecorder()
	h.ServeHTTP(exported, httptest.NewRequest(http.MethodGet, "/recipes", nil))
	if compactJSON(t, exported.Body.Bytes()) != compactJSON(t, []byte(sampleContent)) {
		t.Fatalf("被拒的请求不该碰持久层：%s", exported.Body.String())
	}
}

// 注册表请求体有上限：超限按 413 拒，不无限制读入内存。
func TestContentRecipesReplaceBodyTooLarge(t *testing.T) {
	h := newContentMux(t, newContentStore(t))

	body := strings.Repeat(" ", maxContentBytes+1)
	rec := putRecipes(t, h, body, "Bearer good-token")
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
}
