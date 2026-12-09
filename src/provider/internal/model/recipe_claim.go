package model

import (
	"fmt"
	"time"
)

// RecipeClaim 是一份配方的认领记录：谁在哪个客户上接了什么单。
//
// 与 qtconsult 的 Claim 同一骨架：配方固定槽位与验收标准，产品只在认领记录上；
// 差别是数据的验收带证据——每条判定除了「谁、什么时候」，还留本次跑出来的东西。
type RecipeClaim struct {
	// ID 记录标识（store 分配）。
	ID string `json:"id"`
	// Recipe 配方 slug，对应 provider 内容里的 recipes[].slug。
	Recipe string `json:"recipe"`
	// Org 认领企业/项目名。
	Org string `json:"org"`
	// Source / Compute / Output 本单接入的三个槽位取值。
	Source  string `json:"source"`
	Compute string `json:"compute"`
	Output  string `json:"output"`
	// Owner / Username 认领人：身份云 sub 与显示名，由服务端回填。
	Owner    string `json:"owner"`
	Username string `json:"username"`
	// CreatedAt 认领时间，RFC3339。
	CreatedAt string `json:"created_at"`
	// Marks 验收判定：验收标准 id → 当前结论（含证据）。
	Marks map[string]RecipeMark `json:"marks"`
	// History 判定留痕：每次判定追加一条，改判不覆盖。
	History []RecipeMarkEntry `json:"history,omitempty"`
}

// RecipeMark 是一条验收标准的当前结论。
type RecipeMark struct {
	Passed bool `json:"passed"`
	// By / At 验证方与时间；验证方默认 qtcloud-data。
	By string `json:"by"`
	At string `json:"at"`
	// Evidence 判定证据：当次跑出来的东西（条数、抽样、日志片段），空串表示没留证。
	Evidence string `json:"evidence,omitempty"`
}

// RecipeMarkEntry 是一次判定的留痕。
type RecipeMarkEntry struct {
	Criterion string `json:"criterion"`
	Passed    bool   `json:"passed"`
	// Verifier 验证方（量潮数据云）。
	Verifier string `json:"verifier"`
	At       string `json:"at"`
	Evidence string `json:"evidence,omitempty"`
}

// GetID 实现 api.Resource。
func (c *RecipeClaim) GetID() string { return c.ID }

// SetID 实现 api.Resource。
func (c *RecipeClaim) SetID(id string) { c.ID = id }

// Validate 检查认领必需字段：配方与三个槽位都要给。
func (c RecipeClaim) Validate() error {
	if c.Recipe == "" {
		return fmt.Errorf("recipe is required")
	}
	if c.Org == "" {
		return fmt.Errorf("org is required")
	}
	if c.Source == "" || c.Compute == "" || c.Output == "" {
		return fmt.Errorf("source / compute / output are required")
	}
	return nil
}

// Mark 记一条判定：当前结论覆盖，留痕追加。
func (c *RecipeClaim) Mark(criterion string, passed bool, verifier, evidence string, at time.Time) error {
	if criterion == "" {
		return fmt.Errorf("criterion is required")
	}
	if evidence == "" {
		return fmt.Errorf("evidence is required: 没留证的判定等于没判")
	}
	stamp := at.UTC().Format(time.RFC3339)
	if c.Marks == nil {
		c.Marks = map[string]RecipeMark{}
	}
	c.Marks[criterion] = RecipeMark{Passed: passed, By: verifier, At: stamp, Evidence: evidence}
	c.History = append(c.History, RecipeMarkEntry{
		Criterion: criterion, Passed: passed, Verifier: verifier, At: stamp, Evidence: evidence,
	})
	return nil
}
