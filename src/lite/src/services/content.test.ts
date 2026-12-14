import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import {
  ContentError,
  SUPPORTED_CONTENT_VERSION,
  allRecipes,
  getRecipe,
  hasContent,
  loadContent,
  reloadContent,
  resetContentForTest,
  setContentForTest,
} from './content'
import { recipesFixture } from '../test/content'

function stubFetch(response: { ok: boolean; status?: number; json: () => Promise<unknown> }) {
  const urls: string[] = []
  const mock = vi.fn(async (url: string) => {
    urls.push(String(url))
    return response
  })
  vi.stubGlobal('fetch', mock)
  return Object.assign(mock, { urls })
}

beforeEach(() => {
  resetContentForTest()
})

afterEach(() => {
  vi.unstubAllGlobals()
  resetContentForTest()
})

describe('内容服务', () => {
  it('装载 provider 载荷后可按 slug 取配方', async () => {
    const mock = stubFetch({ ok: true, status: 200, json: async () => recipesFixture })

    const content = await loadContent()

    // 取数路径带尾斜杠：`GET /recipes/`，基址拼接方式不变
    expect(mock.urls[0]).toMatch(/\/recipes\/$/)
    expect(content.version).toBe(SUPPORTED_CONTENT_VERSION)
    expect(hasContent()).toBe(true)
    expect(allRecipes().map((r) => r.slug)).toEqual(['demo-alpha', 'demo-beta'])
    expect(getRecipe('demo-alpha')?.steps).toHaveLength(3)
    expect(getRecipe('nope')).toBeUndefined()
  })

  it('并发装载只发一次请求', async () => {
    const mock = stubFetch({ ok: true, status: 200, json: async () => recipesFixture })

    await Promise.all([loadContent(), loadContent(), loadContent()])

    expect(mock).toHaveBeenCalledTimes(1)
  })

  it('已装载后再调不重复请求', async () => {
    const mock = stubFetch({ ok: true, status: 200, json: async () => recipesFixture })
    await loadContent()
    await loadContent()

    expect(mock).toHaveBeenCalledTimes(1)
  })

  it('版本不认识时报错，不猜字段', async () => {
    stubFetch({ ok: true, status: 200, json: async () => ({ ...recipesFixture, version: 99 }) })

    await expect(loadContent()).rejects.toThrow(/版本 99 与本端不兼容/)
    expect(hasContent()).toBe(false)
  })

  it('缺 recipes 时报错', async () => {
    stubFetch({ ok: true, status: 200, json: async () => ({ version: 1 }) })

    await expect(loadContent()).rejects.toThrow(/缺 recipes/)
  })

  it('非 2xx 带状态码，504 交给闸门提示唤醒', async () => {
    stubFetch({ ok: false, status: 504, json: async () => ({}) })

    const err = await loadContent().catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ContentError)
    expect((err as ContentError).status).toBe(504)
  })

  it('重试清掉缓存重新拉取', async () => {
    const mock = stubFetch({ ok: true, status: 200, json: async () => recipesFixture })
    await loadContent()
    setContentForTest({ version: 1, recipes: [] })
    expect(allRecipes()).toHaveLength(0)

    await reloadContent()

    expect(mock).toHaveBeenCalledTimes(2)
    expect(allRecipes()).toHaveLength(recipesFixture.recipes.length)
  })
})
