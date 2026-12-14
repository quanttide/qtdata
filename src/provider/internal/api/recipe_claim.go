package api

// 配方认领。
//
// 只有一件事：企业侧认领一份配方，认领人由身份云回填。
// 验证结论不在这里——它在跑过一遍的验证方（量潮数据云）那边，qtdata 不存第二份，
// 也就不需要为写结论另造一套机器令牌。
//
// 接口：
//   - POST /recipe-claims        认领（身份云 Bearer）
//   - GET  /recipe-claims        我认领的（身份云 Bearer）
//   - GET  /recipe-claims/all    全量认领，观测面的数据源（身份云 Bearer）
//   - GET  /recipe-claims/{id}   单条（限本人）

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtdata-provider/internal/content"
	"github.com/quanttide/qtdata-provider/internal/model"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// recipeClaimsCollection 认领记录的集合名。
const recipeClaimsCollection = "qtdata/recipe-claims"

// RecipeCatalog 判断配方是否上架；未上架不受理认领。
type RecipeCatalog func(slug string) bool

// NewRecipeCatalog 用持久层里的配方注册表构造：只认 status 为 live 的 slug，
// wip 的配方在注册表里但未上架，不受理认领。
// 注册表读不到或解析不了时一律不受理（宁可拒认领，也不放宽口径）——
// 每次请求现读，上架一条配方不用重启。
func NewRecipeCatalog(st store.Store) RecipeCatalog {
	return func(slug string) bool {
		raw, err := content.Load(st)
		if err != nil {
			slog.Error("load recipe catalog failed", "error", err)
			return false
		}
		slugs, err := content.LiveSlugs(raw)
		if err != nil {
			slog.Error("parse recipe catalog failed", "error", err)
			return false
		}
		for _, s := range slugs {
			if s == slug {
				return true
			}
		}
		return false
	}
}

// RecipeClaimHandler 认领记录的处理函数。
type RecipeClaimHandler struct {
	Store   store.Store
	Auth    *identity.Client
	Catalog RecipeCatalog
	// Now 可替换（测试注入固定时间）。
	Now func() time.Time
}

// NewRecipeClaimHandler 构造处理器。
func NewRecipeClaimHandler(st store.Store, auth *identity.Client, catalog RecipeCatalog) *RecipeClaimHandler {
	return &RecipeClaimHandler{Store: st, Auth: auth, Catalog: catalog, Now: time.Now}
}

// RegisterRecipeClaimRoutes 挂载四个端点。
func RegisterRecipeClaimRoutes(mux *http.ServeMux, h *RecipeClaimHandler) {
	mux.HandleFunc("POST /recipe-claims", h.create)
	mux.HandleFunc("GET /recipe-claims", h.listMine)
	// 字面段 /all 优先于 {id} 通配（Go 1.22 ServeMux 规则），不会被单条读截走
	mux.HandleFunc("GET /recipe-claims/all", h.listAll)
	mux.HandleFunc("GET /recipe-claims/{id}", h.get)
}

type claimListResponse struct {
	Claims []model.RecipeClaim `json:"claims"`
}

func (h *RecipeClaimHandler) create(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateUser(w, r, h.Auth)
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
	if !h.Catalog(claim.Recipe) {
		WriteError(w, "VALIDATION_ERROR", "配方未上架："+claim.Recipe, http.StatusBadRequest)
		return
	}

	// 归属与认领人以身份云为准，客户端传什么都不采纳
	claim.ID = ""
	claim.Owner = user.Sub
	claim.Username = user.Username
	claim.CreatedAt = h.Now().UTC().Format(time.RFC3339)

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

	WriteJSON(w, claim, http.StatusCreated)
}

func (h *RecipeClaimHandler) listMine(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticateUser(w, r, h.Auth)
	if !ok {
		return
	}
	claims, err := h.loadClaims()
	if err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to list recipe claims", http.StatusInternalServerError)
		return
	}
	mine := make([]model.RecipeClaim, 0, len(claims))
	for _, claim := range claims {
		if claim.Owner == user.Sub {
			mine = append(mine, claim)
		}
	}
	WriteJSON(w, claimListResponse{Claims: mine}, http.StatusOK)
}

// listAll 读全量认领：观测面（studio）要看所有企业认领了什么、槽位填了什么。
// 未登录一律 401，不会公开；暂不区分角色——身份云 userinfo 没有角色字段，
// 角色口径定了再收，不自造 admin 语义。
func (h *RecipeClaimHandler) listAll(w http.ResponseWriter, r *http.Request) {
	if _, ok := authenticateUser(w, r, h.Auth); !ok {
		return
	}
	claims, err := h.loadClaims()
	if err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to list recipe claims", http.StatusInternalServerError)
		return
	}
	WriteJSON(w, claimListResponse{Claims: claims}, http.StatusOK)
}

// get 读一条认领：人身份只能读自己认领的。
func (h *RecipeClaimHandler) get(w http.ResponseWriter, r *http.Request) {
	claim, ok := h.loadClaim(w, r.PathValue("id"))
	if !ok {
		return
	}
	user, ok := authenticateUser(w, r, h.Auth)
	if !ok {
		return
	}
	if claim.Owner != user.Sub {
		WriteError(w, "FORBIDDEN", "只能读自己认领的记录", http.StatusForbidden)
		return
	}
	WriteJSON(w, claim, http.StatusOK)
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
// 认领与内容写入共用这条链路。
func authenticateUser(w http.ResponseWriter, r *http.Request, auth *identity.Client) (identity.User, bool) {
	user, err := auth.UserInfo(r.Context(), r.Header.Get("Authorization"))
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
