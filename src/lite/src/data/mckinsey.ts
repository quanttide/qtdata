/**
 * 数据方案专题：获取麦肯锡官网的营销案例。
 * 归属 market-management 营销管理，属 quanttide-data 领域积累的数据解决方案。
 */

export interface DataSolution {
  name: string
  belongsTo: string
  summary: string
  status: 'wip' | 'draft'
  steps: string[]
}

export const dataSolution: DataSolution = {
  name: '获取麦肯锡官网的营销案例',
  belongsTo: 'market-management 营销管理',
  summary: '从麦肯锡官网采集营销案例，沉淀为营销管理的外部对标素材。',
  status: 'wip',
  steps: [
      "可达性探测：国际站 www.mckinsey.com 本环境不可达（直连与代理均超时），改走中国站 www.mckinsey.com.cn",
      "反爬头：必须带浏览器 User-Agent，默认 UA 被 567 拒绝",
      "定位栏目：/insights 列表页（WordPress 结构）",
      "解析列表：从标题链接提取条目，URL 为 percent-encoded，原样保留",
      "主题筛选：按品牌、营销、消费、增长、客户、体验等关键词过滤（24 条命中 6 条营销案例）",
      "详情补元数据：进详情页取发布日期与主题（日期字段模式待实施补充），结构化为 JSON 元数据，不复制正文"
],
}
