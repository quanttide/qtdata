// 内容服务：数据 Lite 只留壳，配方（目录、归属、摘要、状态、实做步骤）全部由 qtdata-provider 下发。
// 一次拿全（GET /recipes/），存在内存里供各页面同步读取——页面不各自请求、不各自兜底。
import type { Recipe } from '../models/recipe'

const API_BASE_URL: string = import.meta.env.VITE_QTDATA_API_BASE_URL ?? 'http://localhost:8000'

/** 本端能渲染的内容契约版本；服务端版本不认识时不猜字段，页面给提示 */
export const SUPPORTED_CONTENT_VERSION = 1

export interface Content {
  version: number
  recipes: Recipe[]
}

/** 内容异常：版本不认识、网关不可用、响应不是合法自持载荷 */
export class ContentError extends Error {
  constructor(
    message: string,
    readonly status?: number,
  ) {
    super(message)
  }
}

let loaded: Content | null = null
let inflight: Promise<Content> | null = null

/** 已装载的内容；页面在 ContentGate 之后调用，未装载即编程错误 */
export function currentContent(): Content {
  if (!loaded) {
    throw new Error('内容尚未装载：页面必须在 ContentGate 内渲染')
  }
  return loaded
}

/** 配方列表（首页） */
export function allRecipes(): Recipe[] {
  return currentContent().recipes
}

/** 按 slug 取一条配方（详情页）；没有即 undefined */
export function getRecipe(slug: string): Recipe | undefined {
  return allRecipes().find((r) => r.slug === slug)
}

/** 内容是否已装载（闸门据此跳过骨架，测试据此同步渲染） */
export function hasContent(): boolean {
  return loaded !== null
}

/** 测试清场：把内存内容与在途请求一起清掉，用例之间互不影响 */
export function resetContentForTest(): void {
  loaded = null
  inflight = null
}

/** 测试注入：绕过网络，直接给夹具内容 */
export function setContentForTest(content: Content): void {
  loaded = content
  inflight = null
}

function parse(body: unknown): Content {
  if (typeof body !== 'object' || body === null) {
    throw new ContentError('内容载荷不是对象')
  }
  const content = body as Partial<Content>
  if (typeof content.version !== 'number') {
    throw new ContentError('内容载荷缺 version')
  }
  if (content.version !== SUPPORTED_CONTENT_VERSION) {
    throw new ContentError(`内容版本 ${content.version} 与本端不兼容（本端支持 ${SUPPORTED_CONTENT_VERSION}）`)
  }
  if (!Array.isArray(content.recipes)) {
    throw new ContentError('内容载荷缺 recipes')
  }
  return content as Content
}

/** 装载内容：并发调用合并成一次请求，装好后复用 */
export function loadContent(): Promise<Content> {
  if (loaded) {
    return Promise.resolve(loaded)
  }
  if (!inflight) {
    inflight = fetch(`${API_BASE_URL}/recipes/`)
      .then(async (resp) => {
        if (!resp.ok) {
          throw new ContentError('内容加载失败', resp.status)
        }
        return parse(await resp.json())
      })
      .then((content) => {
        loaded = content
        return content
      })
      .finally(() => {
        inflight = null
      })
  }
  return inflight
}

/** 重试入口：清掉内存内容与在途请求，重新拉取 */
export function reloadContent(): Promise<Content> {
  loaded = null
  inflight = null
  return loadContent()
}
