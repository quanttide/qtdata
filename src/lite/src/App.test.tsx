import { describe, it, expect, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from './App'
import { resetContentForTest, setContentForTest } from './services/content'
import { recipesFixture } from './test/content'

// 内容已在内存，闸门不发请求：这些用例只看外壳
beforeEach(() => {
  resetContentForTest()
  setContentForTest(recipesFixture)
})

// 冒烟：首页渲染品牌，未知路径回首页，无导航菜单
describe('页面渲染冒烟', () => {
  it('首页渲染品牌', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    expect(screen.getAllByText('量潮数据 Lite').length).toBeGreaterThan(0)
  })

  it('未知路径重定向到首页', () => {
    window.history.pushState({}, '', '/whatever')
    render(<App />)
    expect(screen.getAllByText('量潮数据 Lite').length).toBeGreaterThan(0)
  })

  it('无导航菜单与配置项', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    expect(document.querySelectorAll('nav').length).toBe(0)
    expect(screen.queryByText(/设置|目录|选课|课表/)).toBeNull()
  })
})

afterEach(() => {
  cleanup()
  resetContentForTest()
})
