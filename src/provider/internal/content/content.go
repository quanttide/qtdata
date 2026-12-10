// Package content 承载对外下发的内容数据（配方注册表）。
//
// 内容不是代码，不进二进制：数据放持久层，键为 content/recipes，
// 由 GET /content 按请求读出并装配成载荷。开发用 file 驱动，生产用 oss 驱动，
// 同一套代码；上线一条配方 = 换持久层里的那份数据，不发版、不重启。
//
// 历史原因：此包曾用 go:embed 把 recipes.json 打进二进制，改一条配方要发一版 provider，
// 与「内容归数据、代码归代码」相反，2026-12-10 起废弃。
package content

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/quanttide/qtdata-provider/internal/store"
)

// 内容在持久层里的位置：集合 content，记录 recipes。
const (
	Collection = "content"
	RecipesID  = "recipes"
)

// ContentVersion 内容载荷契约版本。
// Lite 按它判断自己能否渲染：版本不认识时页面给提示，不猜字段。
const ContentVersion = 1

// Load 从持久层读取配方注册表原文（JSON 数组）。
// 读不到就报错，不拿空数组兜底——内容缺失是故障，不是「零条配方」。
func Load(st store.Store) ([]byte, error) {
	raw, err := st.Get(Collection, RecipesID)
	if err != nil {
		return nil, fmt.Errorf("content: 配方注册表读取失败: %w", err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("content: 配方注册表不是 JSON 数组: %w", err)
	}
	return raw, nil
}

// Payload 把配方注册表原文装配成下发载荷：{"version":1,"recipes":[...]}。
func Payload(recipes []byte) []byte {
	body := make([]byte, 0, len(recipes)+32)
	body = append(body, `{"version":`...)
	body = append(body, strconv.Itoa(ContentVersion)...)
	body = append(body, `,"recipes":`...)
	body = append(body, recipes...)
	body = append(body, '}')
	return body
}

// Slugs 从配方注册表原文取出全部 slug，按出现顺序。
func Slugs(recipes []byte) ([]string, error) {
	var rows []struct {
		Slug string `json:"slug"`
	}
	if err := json.Unmarshal(recipes, &rows); err != nil {
		return nil, fmt.Errorf("content: 配方注册表不是 JSON 数组: %w", err)
	}
	slugs := make([]string, 0, len(rows))
	for _, r := range rows {
		slugs = append(slugs, r.Slug)
	}
	return slugs, nil
}
