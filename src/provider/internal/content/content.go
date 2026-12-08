// Package content 承载仓内自持的内容数据。
// 数据文件进仓，本包经 go:embed 原样下发，与 qtclass provider 同一做法：
// 仓内是缓存不是事实源，改内容 = 改 JSON 再发一版 provider。
package content

import (
	_ "embed"
	"strconv"
)

// 内容数据文件。一份数组一个文件，改一条不影响其他。
//
//go:embed data/recipes.json
var recipesJSON []byte

// ContentVersion 内容载荷契约版本。
// Lite 按它判断自己能否渲染：版本不认识时页面给提示，不猜字段。
const ContentVersion = 1

// RecipesJSON 配方注册表（目录与步骤同址，一条记录一处实做方案）。
func RecipesJSON() []byte { return recipesJSON }

// ContentJSON Lite 内容载荷：配方一次下发。
// 装配在这里做，避免把同一份数据在多个文件里重复存一遍。
func ContentJSON() []byte {
	body := make([]byte, 0, len(recipesJSON)+32)
	body = append(body, `{"version":`...)
	body = append(body, strconv.Itoa(ContentVersion)...)
	body = append(body, `,"recipes":`...)
	body = append(body, recipesJSON...)
	body = append(body, '}')
	return body
}
