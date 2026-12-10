package api

import (
	"log/slog"
	"net/http"

	"github.com/quanttide/qtdata-provider/internal/content"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// RegisterContentRoutes 挂载内容下发：GET /content。
//
// 内容按请求从持久层读出（开发 file 驱动、生产 oss 驱动），装配成带 version 闸门的载荷。
// 读不到时回 503 并说明原因，不拿空列表兜底——Lite 见到 503 要报出来，不能显示成「零条配方」。
func RegisterContentRoutes(mux *http.ServeMux, st store.Store) {
	mux.HandleFunc("GET /content", func(w http.ResponseWriter, r *http.Request) {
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
}
