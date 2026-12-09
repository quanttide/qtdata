import '@testing-library/jest-dom/vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, describe, expect, it } from 'vitest'
import { AppRoutes } from '../App'
import { resetContentForTest, setContentForTest } from '../services/content'
import { recipesFixture } from '../test/content'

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
    expect(acceptance).toHaveTextContent(/留证据/)
  })

  it('未知配方回首页', () => {
    renderAt('/recipes/nope')

    expect(screen.getByRole('heading', { level: 1, name: 'Recipes' })).toBeInTheDocument()
  })
})
