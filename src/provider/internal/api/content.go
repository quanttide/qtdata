package api

import "net/http"

// RegisterContentRoutes 挂载内容下发：GET /content。
// 与 qtclass provider 同形：仓内自持 JSON 原样下发，带 version 闸门，不碰 store。
func RegisterContentRoutes(mux *http.ServeMux, contentJSON []byte) {
	mux.HandleFunc("GET /content", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(contentJSON)
	})
}
