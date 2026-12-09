package api

// 配方认领与验收判定。
//
// 配方契约由内容下发（go:embed 的 recipes.json）；认领与判定走 store 落盘：
//   - POST /api/v1/qtdata/recipe-claims                        认领一份配方（带本单三个槽位）
//   - GET  /api/v1/qtdata/recipe-claims                        全部认领（台账）
//   - GET  /api/v1/qtdata/recipe-claims/{id}                   单条
//   - PUT  /api/v1/qtdata/recipe-claims/{id}/acceptance        落一条判定（必须带证据）
//
// 与咨询的差别在证据：数据的验收能靠跑一遍得结论，所以判定必须留下当次跑出来的东西，
// 没留证的判定按失败处理——「我觉得通过了」不是数据业务的验收。
//
// 认领只认内容里存在的配方：客户端传一个没上架的 slug 不算认领，避免台账里长出不存在的配方。

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/quanttide/qtdata-provider/internal/content"
	"github.com/quanttide/qtdata-provider/internal/model"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// RecipeLister 判断一个配方 slug 是否已上架。
type RecipeLister func(slug string) bool

// NewRecipeLister 用内容里的注册表构造 slug 判定。
func NewRecipeLister() RecipeLister {
	type recipeRow struct {
		Slug string `json:"slug"`
	}
	var rows []recipeRow
	if err := json.Unmarshal(content.RecipesJSON(), &rows); err != nil {
		// 内容坏了不该拦住服务启动：认领接口按「没有这个配方」处理，问题在内容测试里暴露
		return func(string) bool { return false }
	}
	known := make(map[string]bool, len(rows))
	for _, row := range rows {
		known[row.Slug] = true
	}
	return func(slug string) bool { return known[slug] }
}

type acceptanceRequest struct {
	Criterion string `json:"criterion"`
	Passed    bool   `json:"passed"`
	By        string `json:"by"`
	Evidence  string `json:"evidence"`
}

// RegisterRecipeClaimRoutes 挂载配方认领与判定。无鉴权，与仓内其他 CRUD 同级别；
// 身份接入（谁认领、谁判定）是下一步，接入前 by 由调用方自报。
func RegisterRecipeClaimRoutes(mux *http.ServeMux, st store.Store, known RecipeLister) {
	h := &resource[*model.RecipeClaim]{
		store:      st,
		collection: "qtdata/recipe-claims",
		newItem:    func() *model.RecipeClaim { return new(model.RecipeClaim) },
		validate: func(c *model.RecipeClaim) string {
			if err := c.Validate(); err != nil {
				return err.Error()
			}
			if !known(c.Recipe) {
				return "配方未上架：" + c.Recipe
			}
			return ""
		},
		onCreate: func(c *model.RecipeClaim) {
			if c.CreatedAt == "" {
				c.CreatedAt = nowRFC3339()
			}
			if c.Marks == nil {
				c.Marks = map[string]model.RecipeMark{}
			}
		},
	}

	mux.HandleFunc("GET /api/v1/qtdata/recipe-claims", h.list)
	mux.HandleFunc("POST /api/v1/qtdata/recipe-claims", h.create)
	mux.HandleFunc("GET /api/v1/qtdata/recipe-claims/{id}", h.get)
	mux.HandleFunc("PUT /api/v1/qtdata/recipe-claims/{id}/acceptance", func(w http.ResponseWriter, r *http.Request) {
		markAcceptance(w, r, st)
	})
}

// markAcceptance 落一条判定：当前结论覆盖、留痕追加，证据必填。
func markAcceptance(w http.ResponseWriter, r *http.Request, st store.Store) {
	id := r.PathValue("id")
	data, err := st.Get("qtdata/recipe-claims", id)
	if err != nil {
		WriteError(w, "NOT_FOUND", "recipe claim not found", http.StatusNotFound)
		return
	}

	var claim model.RecipeClaim
	if err := json.Unmarshal(data, &claim); err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to parse recipe claim", http.StatusInternalServerError)
		return
	}

	var req acceptanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, "INVALID_INPUT", "invalid request body", http.StatusBadRequest)
		return
	}
	by := req.By
	if by == "" {
		by = "未署名"
	}
	if err := claim.Mark(req.Criterion, req.Passed, by, req.Evidence, time.Now()); err != nil {
		WriteError(w, "VALIDATION_ERROR", err.Error(), http.StatusBadRequest)
		return
	}

	updated, err := json.Marshal(&claim)
	if err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to encode recipe claim", http.StatusInternalServerError)
		return
	}
	if err := st.Update("qtdata/recipe-claims", id, updated); err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to save recipe claim", http.StatusInternalServerError)
		return
	}
	WriteJSON(w, &claim, http.StatusOK)
}
