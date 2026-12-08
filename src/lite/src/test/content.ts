// 测试夹具：内容一律来自 provider 仓内载荷（GET /content 的同一份数据）。
// 这样测试走的是真实链路——provider 数据 → lite 渲染；内容变更时断言随 provider 一起更新。
import recipeRows from '../../../provider/internal/content/data/recipes.json'
import type { Content } from '../services/content'
import type { Recipe } from '../models/recipe'

export const recipesFixture: Content = {
  version: 1,
  recipes: recipeRows as unknown as Recipe[],
}
