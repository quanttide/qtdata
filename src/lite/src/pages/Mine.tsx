// 我的：未登录显示登录表单，已登录显示账号信息与退出。
// 登录态来自 react-quanttide-auth（内部即 quanttide-auth：唤醒重试、失败语义、token 存储都在包里），
// 页面只负责展示，不再自己持有 token 或调 /userinfo。
import { useState, type FormEvent } from 'react'
import { AuthError, WAKING_HINT, useAuth } from 'react-quanttide-auth'

// 登录表单：账号（手机号/邮箱/用户名）+ 密码
function LoginForm() {
  const { login } = useAuth()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [hint, setHint] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setLoading(true)
    setHint(null)
    setError(null)
    try {
      await login(username.trim(), password, {
        // 唤醒提示口径由包提供（hint 已含「第 n/N 次」），页面不自写文案
        onRetry: ({ hint }) => setHint(hint),
      })
    } catch (err) {
      setHint(null)
      if (err instanceof AuthError && err.waking) {
        setError(WAKING_HINT)
      } else if (err instanceof AuthError && err.status !== 401) {
        // 服务端英文原文（error_description 等）不上界面，只留在网络面板
        setError('登录失败，请稍后重试')
      } else {
        setError(err instanceof AuthError ? err.message : '登录失败，请检查网络')
      }
      setLoading(false)
    }
  }

  return (
    <section className="mineCard">
      <h1>登录</h1>
      <p className="liteNote">用量潮账号登录，登录后可在这里看到自己的账号信息。</p>
      <form onSubmit={submit}>
        <input
          className="field"
          aria-label="账号（手机号/邮箱/用户名）"
          placeholder="账号（手机号/邮箱/用户名）"
          autoComplete="username"
          value={username}
          onChange={(e) => setUsername(e.target.value)}
        />
        <input
          className="field"
          aria-label="密码"
          placeholder="密码"
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        {hint && <p className="liteNote">{hint}</p>}
        {error && <p className="liteError">{error}</p>}
        <button className="primaryButton" type="submit" disabled={loading}>
          {loading ? '登录中…' : '登录'}
        </button>
      </form>
    </section>
  )
}

// 账号信息：昵称/用户名/邮箱，底部退出登录
function AccountInfo() {
  const { info, infoError, logout, reload } = useAuth()

  if (infoError) {
    return (
      <section className="mineCard">
        <p className="liteError">{infoError}</p>
        <button type="button" className="primaryButton" onClick={() => void reload()}>
          重试
        </button>
      </section>
    )
  }

  if (!info) {
    return <p className="liteNote">加载中…</p>
  }

  const value = (text: string) => (text === '' ? '-' : text)

  return (
    <section className="mineCard">
      <h1>我的</h1>
      <dl className="accountList">
        <div className="accountRow">
          <dt>昵称</dt>
          <dd>{value(info.nickname)}</dd>
        </div>
        <div className="accountRow">
          <dt>用户名</dt>
          <dd>{value(info.username)}</dd>
        </div>
        <div className="accountRow">
          <dt>邮箱</dt>
          <dd>{value(info.email)}</dd>
        </div>
      </dl>
      <button type="button" className="secondaryButton" onClick={logout}>
        退出登录
      </button>
    </section>
  )
}

// 我的：按登录态分两种形态
function Mine() {
  const { token } = useAuth()
  return token ? <AccountInfo /> : <LoginForm />
}

export default Mine
