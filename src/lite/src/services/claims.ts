// 认领：企业侧动作，带登录态。验证结论不在本端，也不在 provider——它在跑过一遍的
// 验证方（量潮数据云）那边，这里不取、不存、不勾。
import type { Recipe } from '../models/recipe'

const API_BASE_URL: string = import.meta.env.VITE_QTDATA_API_BASE_URL ?? 'http://localhost:8000'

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

/** 我认领的配方 */
export async function listMyClaims(token: string): Promise<Claim[]> {
  const body = (await request('/api/v1/qtdata/recipe-claims', token)) as { claims?: Claim[] }
  if (!Array.isArray(body.claims)) {
    throw new ClaimError('认领数据格式不对')
  }
  return body.claims
}

/** 认领一份配方：三个槽位取本单实际接入的产品 */
export async function claimRecipe(
  token: string,
  input: { recipe: string; org: string; source: string; compute: string; output: string },
): Promise<Claim> {
  const body = (await request('/api/v1/qtdata/recipe-claims', token, {
    method: 'POST',
    body: JSON.stringify(input),
  })) as Claim
  if (!body.id) {
    throw new ClaimError('认领数据格式不对')
  }
  return body
}

export type { Recipe }
