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

  it('recipes/market-management 详情展示六步方案', () => {
    renderAt('/recipes/market-management')

    expect(screen.getByText('recipes/market-management')).toBeInTheDocument()
    expect(screen.getByText('market-management 营销管理')).toBeInTheDocument()
    expect(screen.getAllByRole('listitem')).toHaveLength(6)
    expect(screen.getAllByRole('listitem')[0]).toHaveTextContent(/可达性探测/)
  })

  it('未知配方回首页', () => {
    renderAt('/recipes/nope')

    expect(screen.getByRole('heading', { level: 1, name: 'Recipes' })).toBeInTheDocument()
  })
})
