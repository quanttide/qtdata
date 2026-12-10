import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { act, render, screen, cleanup, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from '../App'
import { resetContentForTest, setContentForTest } from '../services/content'
import { recipesFixture } from '../test/content'

const USERINFO = {
  sub: 'u-1',
  username: 'zhangguo',
  email: 'zhangguo@example.com',
  nickname: '量潮同学',
}

function stubUserInfo() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => ({
      ok: true,
      status: 200,
      json: async () => USERINFO,
    })),
  )
}

beforeEach(() => {
  localStorage.clear()
  window.history.pushState({}, '', '/mine')
  // 内容预置进内存：闸门不发请求，fetch 调用次数只反映认证请求
  resetContentForTest()
  setContentForTest(recipesFixture)
})

afterEach(() => {
  cleanup()
  resetContentForTest()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('我的', () => {
  it('未登录渲染登录表单', () => {
    render(<App />)
    expect(screen.getByRole('button', { name: '登录' })).toBeInTheDocument()
    expect(screen.getByLabelText('账号（手机号/邮箱/用户名）')).toBeInTheDocument()
    expect(screen.getByLabelText('密码')).toBeInTheDocument()
  })

  it('已登录渲染账号信息与退出登录', async () => {
    localStorage.setItem('quanttide-auth-jwt', 'fake-token')
    stubUserInfo()
    render(<App />)
    expect(await screen.findByText('量潮同学')).toBeInTheDocument()
    expect(screen.getByText('zhangguo')).toBeInTheDocument()
    expect(screen.getByText('zhangguo@example.com')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '退出登录' })).toBeInTheDocument()
  })

  it('退出登录后回到登录表单并清掉 token', async () => {
    localStorage.setItem('quanttide-auth-jwt', 'fake-token')
    stubUserInfo()
    render(<App />)
    fireEvent.click(await screen.findByRole('button', { name: '退出登录' }))
    expect(await screen.findByRole('button', { name: '登录' })).toBeInTheDocument()
    expect(localStorage.getItem('quanttide-auth-jwt')).toBeNull()
  })

  it('凭证错误：界面统一「账号或密码错误」，不回显英文原文且不重试', async () => {
    const fetchMock = vi.fn(async () => ({
      ok: false,
      status: 401,
      json: async () => ({
        error: 'invalid_grant',
        error_description: 'The provided authorization grant is invalid, expired, revoked',
      }),
    }))
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    fireEvent.change(screen.getByLabelText('账号（手机号/邮箱/用户名）'), {
      target: { value: 'zhangguo' },
    })
    fireEvent.change(screen.getByLabelText('密码'), { target: { value: 'wrong' } })
    fireEvent.click(screen.getByRole('button', { name: '登录' }))
    expect(await screen.findByText('账号或密码错误')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })

  it('服务端非 401 错误：界面给中文口径，不回显英文原文', async () => {
    const fetchMock = vi.fn(async () => ({
      ok: false,
      status: 500,
      json: async () => ({ error: 'server_error', error_description: 'load failed' }),
    }))
    vi.stubGlobal('fetch', fetchMock)
    render(<App />)
    fireEvent.change(screen.getByLabelText('账号（手机号/邮箱/用户名）'), {
      target: { value: 'zhangguo' },
    })
    fireEvent.change(screen.getByLabelText('密码'), { target: { value: 'secret' } })
    fireEvent.click(screen.getByRole('button', { name: '登录' }))
    expect(await screen.findByText('登录失败，请稍后重试')).toBeInTheDocument()
    expect(screen.queryByText(/load failed/i)).toBeNull()
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })

  it('网关 504 时包内自动重试，耗尽后提示唤醒', async () => {
    vi.useFakeTimers()
    const fetchMock = vi.fn(async () => ({ ok: false, status: 504, json: async () => ({}) }))
    vi.stubGlobal('fetch', fetchMock)

    render(<App />)
    fireEvent.change(screen.getByLabelText('账号（手机号/邮箱/用户名）'), {
      target: { value: 'zhangguo' },
    })
    fireEvent.change(screen.getByLabelText('密码'), { target: { value: 'secret' } })
    fireEvent.click(screen.getByRole('button', { name: '登录' }))

    await act(async () => {})
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('button', { name: '登录中…' })).toBeDisabled()
    // onRetry 在等待前回调：首次失败后即提示下一次
    expect(screen.getByText(/第 2\/3 次重试/)).toBeInTheDocument()

    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000)
    })
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expect(screen.getByText(/第 3\/3 次重试/)).toBeInTheDocument()

    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000)
    })
    expect(fetchMock).toHaveBeenCalledTimes(3)
    expect(screen.getByText(/正在唤醒/)).toBeInTheDocument()
  })
})

describe('外壳', () => {
  it('顶栏有「我的」入口', async () => {
    stubUserInfo()
    render(<App />)
    await waitFor(() => expect(screen.getAllByText('我的').length).toBeGreaterThan(0))
  })
})
