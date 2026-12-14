import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { AppRoutes } from '../App'
import { resetContentForTest, setContentForTest } from '../services/content'
import { recipesFixture } from '../test/content'

// 内容预置进内存：这些用例不发请求，只看渲染结果
function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <AppRoutes />
    </MemoryRouter>,
  )
}

beforeEach(() => {
  resetContentForTest()
  setContentForTest(recipesFixture)
})

afterEach(() => {
  cleanup()
})

describe('数据 recipes lite', () => {
  it('首页是 recipes 列表，按 belongsTo 分成打包单元', () => {
    renderAt('/')

    expect(screen.getByRole('heading', { level: 1, name: '配方' })).toBeInTheDocument()
    const link = screen.getByRole('link', { name: /示例配方甲/ })
    expect(link).toHaveAttribute('href', '/recipes/demo-alpha')
  })

  it('配方详情按目标 / 本单接入 / 步骤 / 验收标准四段渲染', () => {
    renderAt('/recipes/demo-alpha')

    // 路由键不上页面：访客看的是配方名与所属分组，不是内部 slug
    expect(screen.queryByText('recipes/demo-alpha')).toBeNull()
    expect(screen.getByText('demo-group 示例分组')).toBeInTheDocument()

    // 本单接入取配方里的 deployment，槽位名取 slots
    const deployment = screen.getByRole('heading', { level: 2, name: '本单接入' }).parentElement!
    expect(deployment).toHaveTextContent('输入数据源')
    expect(deployment).toHaveTextContent('示例站点')

    // 步骤只数「步骤」那一节：验收标准也是列表，别混在一起数
    expect(screen.getByRole('heading', { level: 2, name: '目标' })).toBeInTheDocument()
    const steps = screen.getByRole('heading', { level: 2, name: '步骤' }).parentElement!
    expect(steps.querySelectorAll('li')).toHaveLength(3)
    expect(steps.querySelector('li')).toHaveTextContent(/步骤一/)

    const acceptance = screen.getByRole('heading', { level: 2, name: '验收标准' }).parentElement!
    expect(acceptance.querySelectorAll('li').length).toBeGreaterThanOrEqual(2)
    expect(acceptance).toHaveTextContent(/怎么判/)
    // 验收标准只讲怎么判与留什么证：结论在数据云那边，页面不给勾选
    expect(acceptance.querySelectorAll('input')).toHaveLength(0)
  })

  it('deployment 缺省时本单接入整段不渲染', () => {
    renderAt('/recipes/demo-beta')

    expect(screen.queryByRole('heading', { level: 2, name: '本单接入' })).toBeNull()
    expect(screen.getByRole('heading', { level: 2, name: '步骤' })).toBeInTheDocument()
  })

  it('认领入口不在 lite：详情页不给表单与认领按钮', () => {
    renderAt('/recipes/demo-alpha')

    expect(document.querySelectorAll('form, input')).toHaveLength(0)
    expect(screen.queryByRole('button', { name: /认领/ })).toBeNull()
    expect(screen.queryByText(/已认领|未认领/)).toBeNull()
  })

  it('未知配方回首页', () => {
    renderAt('/recipes/nope')

    expect(screen.getByRole('heading', { level: 1, name: '配方' })).toBeInTheDocument()
  })
})
