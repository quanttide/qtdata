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
  status: 'draft',
  steps: ['待分解——方案已登记，采集范围与结构化口径随实施补充。'],
}
