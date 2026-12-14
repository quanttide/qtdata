package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtdata-provider/internal/content"
	"github.com/quanttide/qtdata-provider/internal/model"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// newRecipeServer 起一个 provider：身份云用假上游。
func newRecipeServer(t *testing.T) http.Handler {
	t.Helper()
	h, _ := newRecipeServerWithStore(t)
	return h
}

// newFakeIdentity 起假身份云：Bearer good-token 放行，其余一律 401。
// 认领与内容写入的鉴权测试共用这一套 token 约定。
func newFakeIdentity(t *testing.T) *identity.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/userinfo" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer good-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"sub":"sub-1","username":"数据负责人"}`))
	}))
	t.Cleanup(srv.Close)
	return identity.New(srv.URL)
}

// newRecipeServerWithStore 同上，另给 store——跨 owner 的用例要直接写库造数据。
func newRecipeServerWithStore(t *testing.T) (http.Handler, store.Store) {
	t.Helper()

	auth := newFakeIdentity(t)

	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	catalog := func(slug string) bool { return slug == "demo-alpha" }

	mux := http.NewServeMux()
	RegisterRecipeClaimRoutes(mux, NewRecipeClaimHandler(st, auth, catalog))
	return mux, st
}

func call(t *testing.T, h http.Handler, method, path, body, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const claimBody = `{"recipe":"demo-alpha","org":"示例企业","source":"示例列表页","compute":"容器","output":"示例 JSON"}`

func TestClaimRequiresIdentity(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/recipe-claims", claimBody, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据应 401，实得 %d: %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodPost, "/recipe-claims", claimBody, "Bearer bad-token")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("假 token 应 401，实得 %d", rec.Code)
	}
}

func TestClaimFillsOwnerFromIdentity(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/recipe-claims", claimBody, "Bearer good-token")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	var claim model.RecipeClaim
	if err := json.Unmarshal(rec.Body.Bytes(), &claim); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if claim.Owner != "sub-1" || claim.Username != "数据负责人" {
		t.Fatalf("认领人应由身份云回填：%+v", claim)
	}
	if claim.ID == "" || claim.CreatedAt == "" {
		t.Fatalf("应由服务端补 id 与时间：%+v", claim)
	}
}

func TestClaimRejectsUnknownRecipeAndMissingSlots(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/recipe-claims",
		`{"recipe":"not-listed","org":"某企业","source":"a","compute":"b","output":"c"}`, "Bearer good-token")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "未上架") {
		t.Fatalf("未上架配方应 400 且说清原因：%d %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodPost, "/recipe-claims",
		`{"recipe":"demo-alpha","org":"某企业","source":"a"}`, "Bearer good-token")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("缺槽位应 400，实得 %d", rec.Code)
	}
}

func TestMineListScopedToIdentity(t *testing.T) {
	h := newRecipeServer(t)
	call(t, h, http.MethodPost, "/recipe-claims", claimBody, "Bearer good-token")

	rec := call(t, h, http.MethodGet, "/recipe-claims", "", "Bearer good-token")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "demo-alpha") {
		t.Fatalf("我的认领里应有该配方：%d %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodGet, "/recipe-claims", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据读我的认领应 401，实得 %d", rec.Code)
	}
}

func TestNoSubmissionWritePath(t *testing.T) {
	h := newRecipeServer(t)
	rec := call(t, h, http.MethodPost, "/recipe-claims", claimBody, "Bearer good-token")
	var claim model.RecipeClaim
	_ = json.Unmarshal(rec.Body.Bytes(), &claim)

	// 验证结论在数据云那边，qtdata 不留写入接口——也就不存在「谁可以写」的令牌
	for _, path := range []string{
		"/recipe-claims/" + claim.ID + "/acceptance",
		"/recipe-claims/all",
	} {
		rec := call(t, h, http.MethodPut, path, `{"criterion":"coverage","passed":true}`, "Bearer good-token")
		if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
			t.Fatalf("%s 不该存在，实得 %d", path, rec.Code)
		}
	}
}

func TestClaimScopedToOneOwner(t *testing.T) {
	h := newRecipeServer(t)
	rec := call(t, h, http.MethodPost, "/recipe-claims", claimBody, "Bearer good-token")
	var claim model.RecipeClaim
	_ = json.Unmarshal(rec.Body.Bytes(), &claim)

	rec = call(t, h, http.MethodGet, "/recipe-claims/"+claim.ID, "", "Bearer good-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("本人应能读自己的那条：%d %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodGet, "/recipe-claims/"+claim.ID, "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据读单条应 401，实得 %d", rec.Code)
	}
}

func TestAllListRequiresIdentity(t *testing.T) {
	h := newRecipeServer(t)
	call(t, h, http.MethodPost, "/recipe-claims", claimBody, "Bearer good-token")

	rec := call(t, h, http.MethodGet, "/recipe-claims/all", "", "Bearer good-token")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "demo-alpha") {
		t.Fatalf("登录后应读到全量认领：%d %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodGet, "/recipe-claims/all", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据读全量应 401，实得 %d", rec.Code)
	}
}

func TestAllListSpansOwners(t *testing.T) {
	h, st := newRecipeServerWithStore(t)
	call(t, h, http.MethodPost, "/recipe-claims", claimBody, "Bearer good-token")

	// 观测面要看到别家的那条：直接写库（身份云那边的登录人是 sub-1）
	other := model.RecipeClaim{
		ID:        "c-other",
		Recipe:    "demo-alpha",
		Org:       "别家企业",
		Source:    "来源页",
		Compute:   "容器",
		Output:    "JSON",
		Owner:     "sub-2",
		Username:  "别家的人",
		CreatedAt: "2026-12-10T00:00:00Z",
	}
	data, err := json.Marshal(other)
	if err != nil {
		t.Fatalf("编码别家认领: %v", err)
	}
	if _, err := st.Create(recipeClaimsCollection, data); err != nil {
		t.Fatalf("写入别家认领: %v", err)
	}

	rec := call(t, h, http.MethodGet, "/recipe-claims/all", "", "Bearer good-token")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "别家企业") || !strings.Contains(body, "示例企业") {
		t.Fatalf("全量应跨 owner：%d %s", rec.Code, body)
	}

	// 对照：我认领的不能混进别人的
	rec = call(t, h, http.MethodGet, "/recipe-claims", "", "Bearer good-token")
	if strings.Contains(rec.Body.String(), "别家企业") {
		t.Fatalf("我的认领不该混入别人的：%s", rec.Body.String())
	}
}

// 上架只看 status：wip 的配方在注册表里，但认领不受理；live 才受理。
func TestRecipeCatalogOnlyLive(t *testing.T) {
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	raw := []byte(`[{"slug":"demo-wip","status":"wip","steps":["x"]},{"slug":"demo-live","status":"live","steps":["x"]}]`)
	if err := st.Put(content.Collection, content.RecipesID, raw); err != nil {
		t.Fatalf("Put: %v", err)
	}

	catalog := NewRecipeCatalog(st)
	if catalog("demo-wip") {
		t.Error("wip 的配方不该受理认领")
	}
	if !catalog("demo-live") {
		t.Error("live 的配方应受理认领")
	}
	if catalog("demo-missing") {
		t.Error("注册表里没有的 slug 不该受理")
	}
}

// 注册表读不到一律不受理，不放宽口径。
func TestRecipeCatalogWithoutContent(t *testing.T) {
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	if NewRecipeCatalog(st)("demo-live") {
		t.Error("读不到注册表时不该受理任何认领")
	}
}
