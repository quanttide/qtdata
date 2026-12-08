// 我的：未登录显示登录表单，已登录显示账号信息与退出。
// 登录接入 quanttide-auth 包（唤醒重试在包内：502/503/504 自动重试 3 次 × 3 秒），
// 与 qtcloud-auth lite 同一套约定——页面只处理最终结果，不各写重试循环。
import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { AuthError, authClient, type UserInfo } from '../services/auth'

interface LoginFormProps {
  onSuccess: () => void
}

// 登录表单：账号（手机号/邮箱/用户名）+ 密码
function LoginForm({ onSuccess }: LoginFormProps) {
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
      await authClient.login(username.trim(), password, {
        onRetry: ({ attempt, retries }) =>
          setHint(`认证服务正在唤醒（首次访问约 1 分钟），第 ${attempt}/${retries} 次重试…`),
      })
      onSuccess()
    } catch (err) {
      setHint(null)
      if (err instanceof AuthError && err.waking) {
        setError('认证服务正在唤醒（首次访问约 1 分钟），请稍后重试')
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

interface AccountInfoProps {
  token: string
  onLogout: () => void
}

// 账号信息：昵称/用户名/邮箱，底部退出登录
function AccountInfo({ token, onLogout }: AccountInfoProps) {
  const [info, setInfo] = useState<UserInfo | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  // 状态只在 promise 回调里更新：effect 体内同步 setState 会触发级联渲染
  const load = useCallback((): Promise<void> => {
    return authClient.fetchUserInfo().then(
      (next) => {
        setInfo(next)
        setError(null)
        setLoading(false)
      },
      () => {
        setError('加载账号信息失败，请稍后重试')
        setLoading(false)
      },
    )
  }, [])

  useEffect(() => {
    void load()
  }, [load, token])

  if (loading) {
    return <p className="liteNote">加载中…</p>
  }

  if (error) {
    return (
      <section className="mineCard">
        <p className="liteError">{error}</p>
        <button
          type="button"
          className="primaryButton"
          onClick={() => {
            setLoading(true)
            void load()
          }}
        >
          重试
        </button>
      </section>
    )
  }

  const value = (text: string) => (text === '' ? '-' : text)

  return (
    <section className="mineCard">
      <h1>我的</h1>
      <dl className="accountList">
        <div className="accountRow">
          <dt>昵称</dt>
          <dd>{value(info?.nickname ?? '')}</dd>
        </div>
        <div className="accountRow">
          <dt>用户名</dt>
          <dd>{value(info?.username ?? '')}</dd>
        </div>
        <div className="accountRow">
          <dt>邮箱</dt>
          <dd>{value(info?.email ?? '')}</dd>
        </div>
      </dl>
      <button type="button" className="secondaryButton" onClick={onLogout}>
        退出登录
      </button>
    </section>
  )
}

// 我的：按本地是否有 token 分两种形态
function Mine() {
  const [token, setToken] = useState<string | null>(() => authClient.token())

  if (!token) {
    return <LoginForm onSuccess={() => setToken(authClient.token())} />
  }

  const logout = () => {
    authClient.logout()
    setToken(null)
  }

  return <AccountInfo token={token} onLogout={logout} />
}

export default Mine
