// 配方模型：字段与 provider 的 internal/content/data/recipes.json 一致。
// lite 只留壳，内容由 qtdata-provider 下发，这里不存任何配方数据。
export interface Recipe {
  slug: string
  name: string
  belongsTo: string
  summary: string
  status: 'wip' | 'live'
  steps: string[]
}
