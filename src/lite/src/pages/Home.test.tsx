import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { AuthProvider } from 'react-quanttide-auth'
import { AppRoutes } from '../App'
import { resetContentForTest, setContentForTest } from '../services/content'
import { ClaimProvider } from '../services/claimContext'
import { recipesFixture } from '../test/content'

// 认领名单与身份都走后端：这里只桩住这两类请求，内容走真实夹具
function stubFetch(claims: unknown[] = []) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string) => {
      const path = String(url)
      if (path.endsWith('/userinfo')) {
        return { ok: true, status: 200, json: async () => ({ sub: 'sub-1', username: 'u' }) }
      }
      if (path.includes('/recipe-claims')) {
        return { ok: true, status: 200, json: async () => ({ claims }) }
      }
      throw new Error(`未预期的请求：${path}`)
    }),
  )
}

function renderAt(path: string) {
  return render(
    <AuthProvider>
      <MemoryRouter initialEntries={[path]}>
        <ClaimProvider>
          <AppRoutes />
        </ClaimProvider>
      </MemoryRouter>
    </AuthProvider>,
  )
}

beforeEach(() => {
  localStorage.clear()
  resetContentForTest()
  setContentForTest(recipesFixture)
  stubFetch()
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('数据 recipes lite', () => {
  it('首页是 recipes 列表，营销管理是其中一个打包单元', () => {
    renderAt('/')

    expect(screen.getByRole('heading', { level: 1, name: 'Recipes' })).toBeInTheDocument()
    const link = screen.getByRole('link', { name: /获取麦肯锡官网的营销案例/ })
    expect(link).toHaveAttribute('href', '/recipes/market-management')
  })

  it('recipes/market-management 详情给出目标、本单接入、六步方案与验收标准', () => {
    renderAt('/recipes/market-management')

    expect(screen.getByText('recipes/market-management')).toBeInTheDocument()
    expect(screen.getByText('market-management 营销管理')).toBeInTheDocument()

    // 步骤只数「步骤」那一节：验收标准也是列表，别混在一起数
    expect(screen.getByRole('heading', { level: 2, name: '目标' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: '本单接入' })).toBeInTheDocument()
    const steps = screen.getByRole('heading', { level: 2, name: '步骤' }).parentElement!
    expect(steps.querySelectorAll('li')).toHaveLength(6)
    expect(steps.querySelector('li')).toHaveTextContent(/可达性探测/)

    const acceptance = screen.getByRole('heading', { level: 2, name: '验收标准' }).parentElement!
    expect(acceptance.querySelectorAll('li').length).toBeGreaterThanOrEqual(5)
    expect(acceptance).toHaveTextContent(/怎么判/)
    // 结论只读：给的是「谁验的 / 什么时候 / 证据」，不给人勾选
    expect(acceptance).toHaveTextContent(/认领后由量潮数据云验证/)
    expect(acceptance.querySelectorAll('input')).toHaveLength(0)
  })

  it('未知配方回首页', () => {
    renderAt('/recipes/nope')

    expect(screen.getByRole('heading', { level: 1, name: 'Recipes' })).toBeInTheDocument()
  })
})
