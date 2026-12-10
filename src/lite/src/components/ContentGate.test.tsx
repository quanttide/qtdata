import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { render, screen, waitFor, fireEvent } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import ContentGate from './ContentGate'
import { resetContentForTest, setContentForTest } from '../services/content'
import { recipesFixture } from '../test/content'

beforeEach(() => {
  resetContentForTest()
})

afterEach(() => {
  vi.unstubAllGlobals()
  resetContentForTest()
})

describe('内容闸门', () => {
  it('装载中给骨架，成功后渲染子内容', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({ ok: true, status: 200, json: async () => recipesFixture })),
    )

    render(
      <ContentGate>
        <p>配方列表</p>
      </ContentGate>,
    )

    expect(screen.getByText('正在加载配方…')).toBeInTheDocument()
    await waitFor(() => expect(screen.getByText('配方列表')).toBeInTheDocument())
  })

  it('504 提示内容服务连不上，可重试成功', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({ ok: false, status: 504, json: async () => ({}) })
      .mockResolvedValueOnce({ ok: true, status: 200, json: async () => recipesFixture })
    vi.stubGlobal('fetch', fetchMock)

    render(
      <ContentGate>
        <p>配方列表</p>
      </ContentGate>,
    )

    await waitFor(() => expect(screen.getByText('内容服务暂时连不上，稍后再试')).toBeInTheDocument())
    fireEvent.click(screen.getByRole('button', { name: '重新加载' }))
    await waitFor(() => expect(screen.getByText('配方列表')).toBeInTheDocument())
  })

  it('503 按内容缺失提示，不说成冷启动唤醒', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({ ok: false, status: 503, json: async () => ({}) })),
    )

    render(
      <ContentGate>
        <p>配方列表</p>
      </ContentGate>,
    )

    await waitFor(() => expect(screen.getByText('内容暂时不可用，稍后再试')).toBeInTheDocument())
    expect(screen.queryByText(/唤醒/)).toBeNull()
  })

  it('版本不兼容时给出具体原因，不渲染内容', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({ ok: true, status: 200, json: async () => ({ version: 99, recipes: [] }) })),
    )

    render(
      <ContentGate>
        <p>配方列表</p>
      </ContentGate>,
    )

    await waitFor(() => expect(screen.getByText(/版本 99 与本端不兼容/)).toBeInTheDocument())
    expect(screen.queryByText('配方列表')).toBeNull()
  })

  it('内容已在内存时直接渲染，不发请求', () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    setContentForTest(recipesFixture)

    render(
      <ContentGate>
        <p>配方列表</p>
      </ContentGate>,
    )

    expect(screen.getByText('配方列表')).toBeInTheDocument()
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
