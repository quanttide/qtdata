// 认领与验证结论：认领是企业侧动作（带登录态），验证结论只读——写入口在量潮数据云，
// 用户侧不提供「通过/不通过」的勾选：一手结论必须来自跑过一遍的验证方。
import type { Recipe } from '../models/recipe'

const API_BASE_URL: string = import.meta.env.VITE_QTDATA_API_BASE_URL ?? 'http://localhost:8000'

export interface Mark {
  passed: boolean
  /** 验证方，默认 qtcloud-data */
  by: string
  at: string
  evidence?: string
}

export interface MarkEntry {
  criterion: string
  passed: boolean
  verifier: string
  at: string
  evidence?: string
}

export interface Claim {
  id: string
  recipe: string
  org: string
  source: string
  compute: string
  output: string
  owner: string
  username: string
  created_at: string
  marks: Record<string, Mark>
  history?: MarkEntry[]
}

export interface ClaimRow {
  claim: Claim
  /** 契约里每条标准都由验证方判通过才为 true */
  verified: boolean
  /** 已通过 / 契约条数 */
  progress: string
}

export class ClaimError extends Error {
  constructor(
    message: string,
    readonly status?: number,
  ) {
    super(message)
  }
}

async function request(path: string, token: string, init?: RequestInit): Promise<unknown> {
  const resp = await fetch(`${API_BASE_URL}${path}`, {
    ...init,
    headers: {
      ...(init?.headers ?? {}),
      Authorization: `Bearer ${token}`,
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
    },
  })
  if (!resp.ok) {
    throw new ClaimError(messageOf(resp.status), resp.status)
  }
  return resp.json()
}

function messageOf(status: number): string {
  switch (status) {
    case 401:
      return '登录已失效，请重新登录'
    case 403:
      return '只能看自己认领的记录'
    case 502:
    case 503:
    case 504:
      return '身份服务正在唤醒，稍后再试'
    default:
      return '请求没成功，请稍后再试'
  }
}

/** 我认领的配方（含验证状态） */
export async function listMyClaims(token: string): Promise<ClaimRow[]> {
  const body = (await request('/api/v1/qtdata/recipe-claims', token)) as { claims?: ClaimRow[] }
  if (!Array.isArray(body.claims)) {
    throw new ClaimError('认领数据格式不对')
  }
  return body.claims
}

/** 认领一份配方：三个槽位取本单实际接入的产品 */
export async function claimRecipe(
  token: string,
  input: { recipe: string; org: string; source: string; compute: string; output: string },
): Promise<ClaimRow> {
  const body = (await request('/api/v1/qtdata/recipe-claims', token, {
    method: 'POST',
    body: JSON.stringify(input),
  })) as ClaimRow
  if (!body.claim) {
    throw new ClaimError('认领数据格式不对')
  }
  return body
}

export type { Recipe }
