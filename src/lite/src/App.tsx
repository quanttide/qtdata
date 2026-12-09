import { Link, BrowserRouter, Navigate, Routes, Route } from 'react-router-dom'
import { AuthProvider } from 'react-quanttide-auth'
import ContentGate from './components/ContentGate'
import { ClaimProvider } from './services/claimContext'
import Home from './pages/Home'
import Mine from './pages/Mine'
import RecipeDetail from './pages/RecipeDetail'
import { ROUTE_PATHS } from './routes'
import './App.css'

// 路由表单独导出，便于测试
export function AppRoutes() {
  return (
    <Routes>
      <Route path={ROUTE_PATHS.home} element={<Home />} />
      <Route path={ROUTE_PATHS.recipeItem} element={<RecipeDetail />} />
      <Route path={ROUTE_PATHS.mine} element={<Mine />} />
      <Route path="*" element={<Navigate to={ROUTE_PATHS.home} replace />} />
    </Routes>
  )
}

// 外壳：只留品牌，无导航菜单、无配置——lite 惯例；登录态由 AuthProvider 全站提供
function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <ClaimProvider>
          <div className="liteApp">
            <header className="liteHeader">
              <span className="liteBrand">量潮数据 Lite</span>
              <Link to={ROUTE_PATHS.mine} className="liteLink">
                我的
              </Link>
            </header>
            <main className="liteMain">
              <ContentGate>
                <AppRoutes />
              </ContentGate>
            </main>
          </div>
        </ClaimProvider>
      </BrowserRouter>
    </AuthProvider>
  )
}

export default App
