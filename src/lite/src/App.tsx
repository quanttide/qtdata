import { BrowserRouter, Navigate, Routes, Route } from 'react-router-dom'
import ContentGate from './components/ContentGate'
import Home from './pages/Home'
import RecipeDetail from './pages/RecipeDetail'
import { ROUTE_PATHS } from './routes'
import './App.css'

// 路由表单独导出，便于测试
export function AppRoutes() {
  return (
    <Routes>
      <Route path={ROUTE_PATHS.home} element={<Home />} />
      <Route path={ROUTE_PATHS.recipeItem} element={<RecipeDetail />} />
      <Route path="*" element={<Navigate to={ROUTE_PATHS.home} replace />} />
    </Routes>
  )
}

// 外壳：只留品牌，无导航菜单、无配置——lite 惯例
function App() {
  return (
    <BrowserRouter>
      <div className="liteApp">
        <header className="liteHeader">
          <span className="liteBrand">量潮数据</span>
        </header>
        <main className="liteMain">
          <ContentGate>
            <AppRoutes />
          </ContentGate>
        </main>
      </div>
    </BrowserRouter>
  )
}

export default App
