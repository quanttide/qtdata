package api

import (
	"net/http"

	"github.com/quanttide/qtdata-provider/internal/model"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// RegisterDatasetRoutes 挂载数据集 CRUD：/datasets。
// 路由与语义沿用 examples/dataset-api 参考实现，2026-09-24 整合回 provider。
func RegisterDatasetRoutes(mux *http.ServeMux, st store.Store) {
	h := &resource[*model.QtDataDataset]{
		store:      st,
		collection: "qtdata/datasets",
		newItem:    func() *model.QtDataDataset { return new(model.QtDataDataset) },
		validate: func(d *model.QtDataDataset) string {
			if d.Name == "" {
				return "name is required"
			}
			return ""
		},
		onCreate: func(d *model.QtDataDataset) {
			if d.CreatedAt == "" {
				d.CreatedAt = nowRFC3339()
			}
		},
	}
	mux.HandleFunc("GET /datasets", h.list)
	mux.HandleFunc("POST /datasets", h.create)
	mux.HandleFunc("GET /datasets/{id}", h.get)
	mux.HandleFunc("PUT /datasets/{id}", h.update)
	mux.HandleFunc("DELETE /datasets/{id}", h.delete)
}
