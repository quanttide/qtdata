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
	"bytes"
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

// 配方状态取值。认领只受理 live。
const (
	StatusWIP  = "wip"
	StatusLive = "live"
)

// Recipe 是注册表里一条配方中被程序读到的字段：上架判定看 slug 与 status，
// 导入校验还要看 steps 与验收标准 id。其余字段只随原文流转，不进结构体。
type Recipe struct {
	Slug       string   `json:"slug"`
	Status     string   `json:"status"`
	Steps      []string `json:"steps"`
	Acceptance []struct {
		ID string `json:"id"`
	} `json:"acceptance"`
}

// Load 从持久层读取配方注册表原文（JSON 数组）。
// 读不到就报错，不拿空数组兜底——内容缺失是故障，不是「零条配方」。
func Load(st store.Store) ([]byte, error) {
	raw, err := st.Get(Collection, RecipesID)
	if err != nil {
		return nil, fmt.Errorf("content: 配方注册表读取失败: %w", err)
	}
	if _, err := Parse(raw); err != nil {
		return nil, err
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

// Parse 解析注册表原文。首字符必须是 '['：null、{} 与空文都不是注册表，
// 不能因为 json.Unmarshal 不报错就放过——那会把 null 当成「零条配方」下发。
func Parse(recipes []byte) ([]Recipe, error) {
	trimmed := bytes.TrimSpace(recipes)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, fmt.Errorf("content: 配方注册表不是 JSON 数组")
	}
	var rows []Recipe
	if err := json.Unmarshal(trimmed, &rows); err != nil {
		return nil, fmt.Errorf("content: 配方注册表不是 JSON 数组: %w", err)
	}
	return rows, nil
}

// Validate 解析并校验一份待写入的注册表：先 Parse，再逐条过写入规矩。
// 校验不过就不落盘，API 写入与导入以它为准。
// 规矩：slug 非空且全表不重复、status 只取 wip/live、steps 非空、
// 验收标准 id 非空且在本条配方内不重复。
func Validate(recipes []byte) ([]Recipe, error) {
	rows, err := Parse(recipes)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(rows))
	for _, r := range rows {
		if r.Slug == "" {
			return nil, fmt.Errorf("content: 有配方缺 slug")
		}
		if seen[r.Slug] {
			return nil, fmt.Errorf("content: slug 重复: %s", r.Slug)
		}
		seen[r.Slug] = true

		if r.Status != StatusWIP && r.Status != StatusLive {
			return nil, fmt.Errorf("content: %s 的 status 是 %q，只能是 %s 或 %s", r.Slug, r.Status, StatusWIP, StatusLive)
		}
		if len(r.Steps) == 0 {
			return nil, fmt.Errorf("content: %s 缺 steps", r.Slug)
		}
		ids := make(map[string]bool, len(r.Acceptance))
		for _, a := range r.Acceptance {
			if a.ID == "" {
				return nil, fmt.Errorf("content: %s 有验收标准缺 id", r.Slug)
			}
			if ids[a.ID] {
				return nil, fmt.Errorf("content: %s 的验收标准 id 重复: %s", r.Slug, a.ID)
			}
			ids[a.ID] = true
		}
	}
	return rows, nil
}

// LiveSlugs 取 status 为 live 的 slug，按出现顺序。
// 认领以它为准：wip 的配方在注册表里，但还没上架，不受理认领。
func LiveSlugs(recipes []byte) ([]string, error) {
	rows, err := Parse(recipes)
	if err != nil {
		return nil, err
	}
	slugs := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Status == StatusLive {
			slugs = append(slugs, r.Slug)
		}
	}
	return slugs, nil
}
