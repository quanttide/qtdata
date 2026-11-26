import '@testing-library/jest-dom/vitest'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import Home from './Home'
import { dataSolution } from '../data/mckinsey'

describe('首个内容切片：麦肯锡营销案例', () => {
  it('方案名与业务归属正确', () => {
    render(<Home />)

    expect(screen.getByText('获取麦肯锡官网的营销案例')).toBeInTheDocument()
    expect(screen.getByText('market-management 营销管理')).toBeInTheDocument()
    expect(dataSolution.belongsTo).toBe('market-management 营销管理')
  })

  it('标待分解，步骤如实占位', () => {
    render(<Home />)

    expect(screen.getByText('研发中')).toBeInTheDocument()
    expect(screen.getAllByRole('listitem')).toHaveLength(6)
  })
})
