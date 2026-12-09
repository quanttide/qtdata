package model

import "fmt"

// RecipeClaim 是一份配方的认领记录：谁在哪个客户上接了什么单。
//
// 只记认领。配方与验收标准在契约里，验证结论在量潮数据云那边，这里不存第二份，
// 因而也不需要「谁可以写结论」的授权层。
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
