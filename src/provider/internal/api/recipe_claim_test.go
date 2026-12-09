package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtdata-provider/internal/model"
	"github.com/quanttide/qtdata-provider/internal/store"
)

func newRecipeServer(t *testing.T) http.Handler {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	mux := http.NewServeMux()
	RegisterRecipeClaimRoutes(mux, st, func(slug string) bool { return slug == "market-management" })
	return mux
}

func call(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const claimBody = `{"recipe":"market-management","org":"e2e 企业","source":"www.mckinsey.com.cn /insights","compute":"容器","output":"JSON 元数据","by":"负责人"}`

func TestRecipeClaimCreateAndList(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	var claim model.RecipeClaim
	if err := json.Unmarshal(rec.Body.Bytes(), &claim); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if claim.ID == "" || claim.Recipe != "market-management" || claim.CreatedAt == "" {
		t.Fatalf("认领记录不完整：%+v", claim)
	}

	rec = call(t, h, http.MethodGet, "/api/v1/qtdata/recipe-claims", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "market-management") {
		t.Fatalf("台账里应有该认领：%s", rec.Body.String())
	}
}

func TestRecipeClaimRejectsUnknownRecipe(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims",
		`{"recipe":"not-listed","org":"某企业","source":"a","compute":"b","output":"c"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("未上架配方应 400，实得 %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "未上架") {
		t.Fatalf("拒绝理由应说清是未上架：%s", rec.Body.String())
	}
}

func TestRecipeClaimRejectsMissingSlots(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims",
		`{"recipe":"market-management","org":"某企业","source":"a"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("缺槽位应 400，实得 %d", rec.Code)
	}
}

func TestAcceptanceRequiresEvidence(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody)
	var claim model.RecipeClaim
	_ = json.Unmarshal(rec.Body.Bytes(), &claim)

	rec = call(t, h, http.MethodPut, "/api/v1/qtdata/recipe-claims/"+claim.ID+"/acceptance",
		`{"criterion":"coverage","passed":true,"by":"复核"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("没留证的判定应 400，实得 %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAcceptanceRecordsEvidenceAndKeepsHistory(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPost, "/api/v1/qtdata/recipe-claims", claimBody)
	var claim model.RecipeClaim
	_ = json.Unmarshal(rec.Body.Bytes(), &claim)

	rec = call(t, h, http.MethodPut, "/api/v1/qtdata/recipe-claims/"+claim.ID+"/acceptance",
		`{"criterion":"coverage","passed":false,"by":"跑批人","evidence":"列表页命中 6 条，产出 5 条，差 1"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("mark: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(t, h, http.MethodPut, "/api/v1/qtdata/recipe-claims/"+claim.ID+"/acceptance",
		`{"criterion":"coverage","passed":true,"by":"跑批人","evidence":"命中 6，产出 6，差 0"}`)

	var updated model.RecipeClaim
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode: %v", err)
	}
	mark, ok := updated.Marks["coverage"]
	if !ok || !mark.Passed || !strings.Contains(mark.Evidence, "差 0") {
		t.Fatalf("当前结论应带最新证据：%+v", mark)
	}
	if len(updated.History) != 2 {
		t.Fatalf("改判不覆盖历史，应有两条留痕，实得 %d", len(updated.History))
	}
	if updated.History[0].Passed || !updated.History[1].Passed {
		t.Fatalf("留痕顺序应保持先不通过后通过：%+v", updated.History)
	}
	if updated.History[0].Evidence == "" {
		t.Fatal("留痕要带当次的证据")
	}
}

func TestAcceptanceOnMissingClaimIs404(t *testing.T) {
	h := newRecipeServer(t)

	rec := call(t, h, http.MethodPut, "/api/v1/qtdata/recipe-claims/no-such-id/acceptance",
		`{"criterion":"coverage","passed":true,"by":"x","evidence":"y"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
}
