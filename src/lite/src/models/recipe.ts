// 配方模型：字段与 provider 的 internal/content/data/recipes.json 一致。
// lite 只留壳，内容由 qtdata-provider 下发，这里不存任何配方数据。
//
// 配方是标准化单元的契约：槽位与产品分开——槽位固定三个，具体产品写在 deployment 里，
// 换一个客户只改这一处，验收标准不动。
export interface Criterion {
  id: string
  standard: string
  /** 怎么判：可执行的一步，最好能重跑 */
  check: string
  /** 判完留什么证据 */
  evidence: string
}

export interface Slots {
  source: string
  compute: string
  output: string
}

export interface Deployment {
  source: string
  compute: string
  output: string
}

export interface Recipe {
  slug: string
  name: string
  belongsTo: string
  summary: string
  status: 'wip' | 'live'
  steps: string[]
  /** 目标：一句话说清这份配方交付什么 */
  goal?: string
  slots?: Slots
  /** 本单接入：换一个客户只改这里 */
  deployment?: Deployment
  /** 验收标准：一条一个可判定的结果，随 check 与 evidence 一起定义 */
  acceptance?: Criterion[]
}
