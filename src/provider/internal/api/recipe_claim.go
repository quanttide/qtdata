package api

// 配方认领与验证结论。
//
// 分工（2026-12-09 定）：验证不是人勾出来的，由量潮数据云（qtcloud-data）跑出来。
//   - 认领：企业侧动作，认领人由身份云回填            → 身份云 Bearer
//   - 验证结论写入：量潮数据云跑的结论与证据            → 机器令牌
//   - 台账：管理面看全部认领与验证状态                   → 机器令牌
//
// 因此 Lite 侧只读展示结论，不提供「通过/不通过」的勾选：一手结论必须来自跑过一遍的验证方。
//
// 接口：
//   - POST /api/v1/qtdata/recipe-claims                   认领（身份云）
//   - GET  /api/v1/qtdata/recipe-claims                   我认领的（身份云）
//   - GET  /api/v1/qtdata/recipe-claims/all               全部认领（机器令牌）
//   - PUT  /api/v1/qtdata/recipe-claims/{id}/acceptance   写入一条验证结论（机器令牌）

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtdata-provider/internal/content"
	"github.com/quanttide/qtdata-provider/internal/model"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// 集合名与默认验证方。
const (
	recipeClaimsCollection = "qtdata/recipe-claims"
	defaultVerifier        = "qtcloud-data"
)

// RecipeSpec 是配方契约里认领与验证要用到的部分。
type RecipeSpec struct {
	Slug       string
	Acceptance []string // 验收标准 id，顺序即契约顺序
}

// RecipeCatalog 按 slug 取配方契约；未上架返回 false。
type RecipeCatalog func(slug string) (RecipeSpec, bool)

// NewRecipeCatalog 用内容里的注册表构造：slug、验收标准 id 全部取自契约本身。
func NewRecipeCatalog() RecipeCatalog {
	type criterion struct {
		ID string `json:"id"`
	}
	type row struct {
		Slug       string      `json:"slug"`
		Acceptance []criterion `json:"acceptance"`
	}
	var rows []row
	if err := json.Unmarshal(content.RecipesJSON(), &rows); err != nil {
		return func(string) (RecipeSpec, bool) { return RecipeSpec{}, false }
	}
	specs := make(map[string]RecipeSpec, len(rows))
	for _, r := range rows {
		ids := make([]string, 0, len(r.Acceptance))
		for _, c := range r.Acceptance {
			ids = append(ids, c.ID)
		}
		specs[r.Slug] = RecipeSpec{Slug: r.Slug, Acceptance: ids}
	}
	return func(slug string) (RecipeSpec, bool) {
		spec, ok := specs[slug]
		return spec, ok
	}
}

// RecipeClaimHandler 认领与验证结论的处理函数。
type RecipeClaimHandler struct {
	Store   store.Store
	Auth    *identity.Client
	Catalog RecipeCatalog
	// APIToken 机器令牌；为空表示不鉴权（仅限本地开发）。
	APIToken string
	// Now 可替换（测试注入固定时间）。
	Now func() time.Time
}

// NewRecipeClaimHandler 构造处理器。
func NewRecipeClaimHandler(st store.Store, auth *identity.Client, catalog RecipeCatalog, apiToken string) *RecipeClaimHandler {
	return &RecipeClaimHandler{Store: st, Auth: auth, Catalog: catalog, APIToken: apiToken, Now: time.Now}
}

// RegisterRecipeClaimRoutes 挂载四个端点。
func RegisterRecipeClaimRoutes(mux *http.ServeMux, h *RecipeClaimHandler) {
	mux.HandleFunc("POST /api/v1/qtdata/recipe-claims", h.create)
	mux.HandleFunc("GET /api/v1/qtdata/recipe-claims", h.listMine)
	mux.HandleFunc("GET /api/v1/qtdata/recipe-claims/all", h.listAll)
	mux.HandleFunc("GET /api/v1/qtdata/recipe-claims/{id}", h.get)
	mux.HandleFunc("PUT /api/v1/qtdata/recipe-claims/{id}/acceptance", h.accept)
}

type claimResponse struct {
	Claim model.RecipeClaim `json:"claim"`
	// Verified 五条标准是否都已由验证方判通过（由契约条数与结论算出，不落盘）
	Verified bool `json:"verified"`
	// Progress 已判通过条数 / 契约条数
	Progress string `json:"progress"`
}

type claimListResponse struct {
	Claims []claimResponse `json:"claims"`
}

type acceptanceRequest struct {
	Criterion string `json:"criterion"`
	Passed    bool   `json:"passed"`
	Verifier  string `json:"verifier"`
	Evidence  string `json:"evidence"`
}

func (h *RecipeClaimHandler) create(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authenticateUser(w, r)
	if !ok {
		return
	}

	var claim model.RecipeClaim
	if err := json.NewDecoder(r.Body).Decode(&claim); err != nil {
		WriteError(w, "INVALID_INPUT", "invalid request body", http.StatusBadRequest)
		return
	}
	if err := claim.Validate(); err != nil {
		WriteError(w, "VALIDATION_ERROR", err.Error(), http.StatusBadRequest)
		return
	}
	if _, listed := h.Catalog(claim.Recipe); !listed {
		WriteError(w, "VALIDATION_ERROR", "配方未上架："+claim.Recipe, http.StatusBadRequest)
		return
	}

	// 归属与认领人以身份云为准，客户端传什么都不采纳
	claim.ID = ""
	claim.Owner = user.Sub
	claim.Username = user.Username
	claim.CreatedAt = h.Now().UTC().Format(time.RFC3339)
	claim.Marks = map[string]model.RecipeMark{}
	claim.History = nil

	data, err := json.Marshal(&claim)
	if err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to encode recipe claim", http.StatusInternalServerError)
		return
	}
	id, err := h.Store.Create(recipeClaimsCollection, data)
	if err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to create recipe claim", http.StatusInternalServerError)
		return
	}
	claim.ID = id
	data, _ = json.Marshal(&claim)
	if err := h.Store.Update(recipeClaimsCollection, id, data); err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to persist recipe claim", http.StatusInternalServerError)
		return
	}

	WriteJSON(w, h.withProgress(&claim), http.StatusCreated)
}

func (h *RecipeClaimHandler) listMine(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authenticateUser(w, r)
	if !ok {
		return
	}
	claims, err := h.loadClaims()
	if err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to list recipe claims", http.StatusInternalServerError)
		return
	}
	mine := make([]claimResponse, 0, len(claims))
	for i := range claims {
		if claims[i].Owner == user.Sub {
			mine = append(mine, h.withProgress(&claims[i]))
		}
	}
	WriteJSON(w, claimListResponse{Claims: mine}, http.StatusOK)
}

func (h *RecipeClaimHandler) listAll(w http.ResponseWriter, r *http.Request) {
	if !h.machineAllowed(w, r) {
		return
	}
	claims, err := h.loadClaims()
	if err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to list recipe claims", http.StatusInternalServerError)
		return
	}
	out := make([]claimResponse, 0, len(claims))
	for i := range claims {
		out = append(out, h.withProgress(&claims[i]))
	}
	WriteJSON(w, claimListResponse{Claims: out}, http.StatusOK)
}

// get 读一条认领：机器令牌可读任意一条；人身份只能读自己认领的。
func (h *RecipeClaimHandler) get(w http.ResponseWriter, r *http.Request) {
	claim, ok := h.loadClaim(w, r.PathValue("id"))
	if !ok {
		return
	}
	if h.hasMachineToken(r) {
		WriteJSON(w, h.withProgress(claim), http.StatusOK)
		return
	}
	user, ok := h.authenticateUser(w, r)
	if !ok {
		return
	}
	if claim.Owner != user.Sub {
		WriteError(w, "FORBIDDEN", "只能读自己认领的记录", http.StatusForbidden)
		return
	}
	WriteJSON(w, h.withProgress(claim), http.StatusOK)
}

// accept 写入一条验证结论：机器令牌守卫，证据必填。
func (h *RecipeClaimHandler) accept(w http.ResponseWriter, r *http.Request) {
	if !h.machineAllowed(w, r) {
		return
	}

	claim, ok := h.loadClaim(w, r.PathValue("id"))
	if !ok {
		return
	}

	var req acceptanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, "INVALID_INPUT", "invalid request body", http.StatusBadRequest)
		return
	}
	if spec, listed := h.Catalog(claim.Recipe); listed && !contains(spec.Acceptance, req.Criterion) {
		WriteError(w, "VALIDATION_ERROR", "契约里没有这条验收标准："+req.Criterion, http.StatusBadRequest)
		return
	}

	verifier := strings.TrimSpace(req.Verifier)
	if verifier == "" {
		verifier = defaultVerifier
	}
	if err := claim.Mark(req.Criterion, req.Passed, verifier, req.Evidence, h.Now()); err != nil {
		WriteError(w, "VALIDATION_ERROR", err.Error(), http.StatusBadRequest)
		return
	}

	data, err := json.Marshal(claim)
	if err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to encode recipe claim", http.StatusInternalServerError)
		return
	}
	if err := h.Store.Update(recipeClaimsCollection, claim.ID, data); err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to save recipe claim", http.StatusInternalServerError)
		return
	}
	WriteJSON(w, h.withProgress(claim), http.StatusOK)
}

// withProgress 按契约条数算验证状态：契约里每条都判通过才算 verified。
func (h *RecipeClaimHandler) withProgress(claim *model.RecipeClaim) claimResponse {
	resp := claimResponse{Claim: *claim}
	spec, listed := h.Catalog(claim.Recipe)
	if !listed || len(spec.Acceptance) == 0 {
		return resp
	}
	passed := 0
	for _, id := range spec.Acceptance {
		if mark, ok := claim.Marks[id]; ok && mark.Passed && mark.Evidence != "" {
			passed++
		}
	}
	resp.Verified = passed == len(spec.Acceptance)
	resp.Progress = formatProgress(passed, len(spec.Acceptance))
	return resp
}

func (h *RecipeClaimHandler) loadClaims() ([]model.RecipeClaim, error) {
	data, err := h.Store.List(recipeClaimsCollection)
	if err != nil {
		return nil, err
	}
	var claims []model.RecipeClaim
	if len(data) == 0 {
		return claims, nil
	}
	if err := json.Unmarshal(data, &claims); err != nil {
		return nil, err
	}
	return claims, nil
}

func (h *RecipeClaimHandler) loadClaim(w http.ResponseWriter, id string) (*model.RecipeClaim, bool) {
	data, err := h.Store.Get(recipeClaimsCollection, id)
	if err != nil {
		WriteError(w, "NOT_FOUND", "recipe claim not found", http.StatusNotFound)
		return nil, false
	}
	var claim model.RecipeClaim
	if err := json.Unmarshal(data, &claim); err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to parse recipe claim", http.StatusInternalServerError)
		return nil, false
	}
	return &claim, true
}

// authenticateUser 回查身份云取账号；上游故障按上游故障报，不自行放行。
func (h *RecipeClaimHandler) authenticateUser(w http.ResponseWriter, r *http.Request) (identity.User, bool) {
	user, err := h.Auth.UserInfo(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		switch {
		case errors.Is(err, identity.ErrUnauthorized),
			errors.Is(err, identity.ErrTokenRevoked),
			errors.Is(err, identity.ErrTokenExpired):
			WriteError(w, "UNAUTHORIZED", "登录已失效，请重新登录", http.StatusUnauthorized)
		default:
			WriteError(w, "IDENTITY_UNAVAILABLE", "身份服务不可用，稍后再试", http.StatusBadGateway)
		}
		return identity.User{}, false
	}
	return user, true
}

// hasMachineToken 只判定令牌对不对，不写响应；供「机器或人皆可」的读接口用。
func (h *RecipeClaimHandler) hasMachineToken(r *http.Request) bool {
	if h.APIToken == "" {
		return false
	}
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return ok && raw == h.APIToken
}

// machineAllowed 机器接口的令牌守卫：令牌为空时不鉴权（本地开发）。
func (h *RecipeClaimHandler) machineAllowed(w http.ResponseWriter, r *http.Request) bool {
	if h.APIToken == "" {
		return true
	}
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || raw != h.APIToken {
		WriteError(w, "UNAUTHORIZED", "机器令牌无效", http.StatusUnauthorized)
		return false
	}
	return true
}

// formatProgress 把「已通过条数 / 契约条数」写成一格进度。
func formatProgress(passed, total int) string {
	return strconv.Itoa(passed) + "/" + strconv.Itoa(total)
}

func contains(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}
