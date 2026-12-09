package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtdata-provider/internal/model"
	"github.com/quanttide/qtdata-provider/internal/store"
)

const testToken = "machine-token"

// newRecipeServer 起一个 provider：身份云用假上游，机器令牌为 testToken。
func newRecipeServer(t *testing.T) http.Handler {
	t.Helper()

	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	t.Cleanup(auth.Close)

	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	catalog := func(slug string) (RecipeSpec, bool) {
		if slug == "market-management" {
			return RecipeSpec{Slug: slug, Acceptance: []string{"reachable", "url-intact", "coverage", "fields", "no-body"}}, true
		}
		return RecipeSpec{}, false
	}

	mux := http.NewServeMux()
	RegisterRecipeClaimRoutes(mux, NewRecipeClaimHandler(st, identity.New(auth.URL), catalog, testToken))
	return mux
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

const claimBody = `{"recipe":"market-management","org":"试点企业","source":"/insights 列表页","compute":"容器","output":"JSON 元数据"}`

func TestClaimRequiresIdentity(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据应 401，实得 %d: %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody, "Bearer bad-token")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("假 token 应 401，实得 %d", rec.Code)
	}
}

func TestClaimFillsOwnerFromIdentity(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody, "Bearer good-token")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Claim    model.RecipeClaim `json:"claim"`
		Verified bool              `json:"verified"`
		Progress string            `json:"progress"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Claim.Owner != "sub-1" || resp.Claim.Username != "数据负责人" {
		t.Fatalf("认领人应由身份云回填：%+v", resp.Claim)
	}
	if resp.Verified || resp.Progress != "0/5" {
		t.Fatalf("刚认领不该是可交付：verified=%v progress=%s", resp.Verified, resp.Progress)
	}
}

func TestClaimRejectsUnknownRecipeAndMissingSlots(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims",
		`{"recipe":"not-listed","org":"某企业","source":"a","compute":"b","output":"c"}`, "Bearer good-token")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "未上架") {
		t.Fatalf("未上架配方应 400 且说清原因：%d %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims",
		`{"recipe":"market-management","org":"某企业","source":"a"}`, "Bearer good-token")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("缺槽位应 400，实得 %d", rec.Code)
	}
}

func TestMineListScopedToIdentity(t *testing.T) {
	h := newRecipeServer(t)
	call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody, "Bearer good-token")

	rec := call(t, h, http.MethodGet, "/api/v1/qtdata/recipe-claims", "", "Bearer good-token")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "market-management") {
		t.Fatalf("我的认领里应有该配方：%d %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodGet, "/api/v1/qtdata/recipe-claims", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据读我的认领应 401，实得 %d", rec.Code)
	}
}

func TestAcceptanceIsMachineOnly(t *testing.T) {
	h := newRecipeServer(t)
	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody, "Bearer good-token")
	var created struct {
		Claim model.RecipeClaim `json:"claim"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	path := "/api/v1/qtdata/recipe-claims/" + created.Claim.ID + "/acceptance"
	body := `{"criterion":"coverage","passed":true,"evidence":"24 条命中 7 条"}`

	// 人身份不能写验证结论：验证方是量潮数据云，不是用户
	rec = call(t, h, http.MethodPut, path, body, "Bearer good-token")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("人身份写验证结论应 401，实得 %d: %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodPut, path, body, "Bearer "+testToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("机器令牌应可写，实得 %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAcceptanceRequiresEvidenceAndKnownCriterion(t *testing.T) {
	h := newRecipeServer(t)
	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody, "Bearer good-token")
	var created struct {
		Claim model.RecipeClaim `json:"claim"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	path := "/api/v1/qtdata/recipe-claims/" + created.Claim.ID + "/acceptance"

	rec = call(t, h, http.MethodPut, path, `{"criterion":"coverage","passed":true}`, "Bearer "+testToken)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("没留证应 400，实得 %d: %s", rec.Code, rec.Body.String())
	}

	rec = call(t, h, http.MethodPut, path,
		`{"criterion":"not-in-contract","passed":true,"evidence":"x"}`, "Bearer "+testToken)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("契约里没有的标准应 400，实得 %d", rec.Code)
	}
}

func TestVerifiedOnlyWhenAllCriteriaPass(t *testing.T) {
	h := newRecipeServer(t)
	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody, "Bearer good-token")
	var created struct {
		Claim model.RecipeClaim `json:"claim"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id := created.Claim.ID
	path := "/api/v1/qtdata/recipe-claims/" + id + "/acceptance"

	for _, c := range []string{"reachable", "url-intact", "coverage", "fields"} {
		rec = call(t, h, http.MethodPut, path,
			`{"criterion":"`+c+`","passed":true,"evidence":"第 `+c+` 条证据"}`, "Bearer "+testToken)
		if rec.Code != http.StatusOK {
			t.Fatalf("mark %s: %d %s", c, rec.Code, rec.Body.String())
		}
	}
	var partial struct {
		Verified bool   `json:"verified"`
		Progress string `json:"progress"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &partial)
	if partial.Verified || partial.Progress != "4/5" {
		t.Fatalf("少一条不该是可交付：verified=%v progress=%s", partial.Verified, partial.Progress)
	}

	rec = call(t, h, http.MethodPut, path,
		`{"criterion":"no-body","passed":true,"evidence":"字段只有 title/href/date/topic"}`, "Bearer "+testToken)
	var full struct {
		Verified bool   `json:"verified"`
		Progress string `json:"progress"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &full)
	if !full.Verified || full.Progress != "5/5" {
		t.Fatalf("五条齐了应可交付：verified=%v progress=%s", full.Verified, full.Progress)
	}
}

func TestAcceptanceKeepsHistory(t *testing.T) {
	h := newRecipeServer(t)
	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody, "Bearer good-token")
	var created struct {
		Claim model.RecipeClaim `json:"claim"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	path := "/api/v1/qtdata/recipe-claims/" + created.Claim.ID + "/acceptance"

	call(t, h, http.MethodPut, path,
		`{"criterion":"coverage","passed":false,"evidence":"命中 7，产出 5，差 2"}`, "Bearer "+testToken)
	rec = call(t, h, http.MethodPut, path,
		`{"criterion":"coverage","passed":true,"evidence":"命中 7，产出 7，差 0"}`, "Bearer "+testToken)

	var updated struct {
		Claim model.RecipeClaim `json:"claim"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if len(updated.Claim.History) != 2 {
		t.Fatalf("改判不覆盖历史，应有两条：%d", len(updated.Claim.History))
	}
	if updated.Claim.History[0].Passed || !updated.Claim.History[1].Passed {
		t.Fatalf("留痕顺序应保持先不通过后通过：%+v", updated.Claim.History)
	}
	if updated.Claim.History[0].Verifier != "qtcloud-data" {
		t.Fatalf("默认验证方应是量潮数据云：%+v", updated.Claim.History[0])
	}
	if updated.Claim.History[0].Evidence == "" {
		t.Fatal("留痕要带当次的证据")
	}
}

func TestAdminListNeedsMachineToken(t *testing.T) {
	h := newRecipeServer(t)
	call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody, "Bearer good-token")

	rec := call(t, h, http.MethodGet, "/api/v1/qtdata/recipe-claims/all", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("台账无令牌应 401，实得 %d", rec.Code)
	}
	rec = call(t, h, http.MethodGet, "/api/v1/qtdata/recipe-claims/all", "", "Bearer "+testToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "market-management") {
		t.Fatalf("台账应有该认领：%d %s", rec.Code, rec.Body.String())
	}
}
