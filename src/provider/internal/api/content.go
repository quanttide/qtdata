package api

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtdata-provider/internal/content"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// maxContentBytes 注册表请求体上限：一份注册表远小于此，超限按 413 拒。
const maxContentBytes = 4 << 20

// RegisterContentRoutes 挂载内容端点：
//
//   - GET  /recipes/         下发载荷 {"version":1,"recipes":[...]}，匿名
//   - GET  /recipes          导出注册表原文，核对用，匿名
//   - PUT  /recipes          整体替换注册表（身份云 Bearer），先校验后写
//
// 读路径每次请求从持久层读出（开发 file 驱动、生产 oss 驱动），装配成带 version 闸门的载荷。
// 读不到时回 503 并说明原因，不拿空列表兜底——Lite 见到 503 要报出来，不能显示成「零条配方」。
// 写路径的校验与导出同走 internal/content（content.Validate），校验不过一律不落盘。
func RegisterContentRoutes(mux *http.ServeMux, st store.Store, auth *identity.Client) {
	mux.HandleFunc("GET /recipes/", func(w http.ResponseWriter, r *http.Request) {
		recipes, err := content.Load(st)
		if err != nil {
			slog.Error("load content failed", "error", err)
			WriteJSON(w, map[string]string{"error": "content unavailable"}, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(content.Payload(recipes))
	})
	mux.HandleFunc("GET /recipes", func(w http.ResponseWriter, r *http.Request) {
		exportRecipes(w, st)
	})
	mux.HandleFunc("PUT /recipes", func(w http.ResponseWriter, r *http.Request) {
		replaceRecipes(w, r, st, auth)
	})
}

// authenticateUser 回查身份云取账号；上游故障按上游故障报，不自行放行。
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

// exportRecipes 导出注册表原文：维护流程用它取底稿、做核对。
// oss 驱动下与桶里那份逐字节一致；file 驱动读回会重新排版，比内容不比字节。
func exportRecipes(w http.ResponseWriter, st store.Store) {
	recipes, err := content.Load(st)
	if err != nil {
		slog.Error("export content failed", "error", err)
		WriteJSON(w, map[string]string{"error": "content unavailable"}, http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(recipes)
}

// replaceRecipes 整体替换注册表：身份云鉴权 → 读体 → 校验 → 写入。
// 校验在写入之前，拒绝的请求不碰持久层里的那份。
func replaceRecipes(w http.ResponseWriter, r *http.Request, st store.Store, auth *identity.Client) {
	if _, ok := authenticateUser(w, r, auth); !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxContentBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			WriteError(w, "INVALID_INPUT", "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		WriteError(w, "INVALID_INPUT", "failed to read request body", http.StatusBadRequest)
		return
	}

	rows, err := content.Validate(raw)
	if err != nil {
		WriteError(w, "VALIDATION_ERROR", err.Error(), http.StatusBadRequest)
		return
	}
	if err := st.Put(content.Collection, content.RecipesID, raw); err != nil {
		slog.Error("persist content failed", "error", err)
		WriteError(w, "INTERNAL_ERROR", "failed to persist content", http.StatusInternalServerError)
		return
	}

	slugs := make([]string, 0, len(rows))
	for _, row := range rows {
		slugs = append(slugs, row.Slug)
	}
	WriteJSON(w, map[string]any{"count": len(rows), "slugs": slugs}, http.StatusOK)
}
