// 认领名单的单一落点：登录后问一次服务端，认领成功即时并入；换号/退出自动作废。
// 首页、配方详情、「我的」共用同一份名单。
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useAuth } from 'react-quanttide-auth'
import { claimRecipe, listMyClaims, type ClaimRow } from './claims'
import { ClaimContext, type ClaimContextValue } from './claimContextValue'

export function ClaimProvider({ children }: { children: ReactNode }) {
  const { token } = useAuth()
  const [roster, setRoster] = useState<{ token: string | null; rows: ClaimRow[] }>({
    token: null,
    rows: [],
  })

  useEffect(() => {
    if (!token) return
    let alive = true
    void listMyClaims(token).then(
      (rows) => {
        if (alive) setRoster({ token, rows })
      },
      () => {
        // 名单拉不到不挡页面：按未认领渲染，按下认领时服务端还会再校验
        if (alive) setRoster({ token, rows: [] })
      },
    )
    return () => {
      alive = false
    }
  }, [token])

  const claim = useCallback(
    async (input: { recipe: string; org: string; source: string; compute: string; output: string }) => {
      if (!token) throw new Error('请先登录再认领')
      const row = await claimRecipe(token, input)
      setRoster((prev) => {
        const rest = prev.rows.filter((r) => r.claim.recipe !== row.claim.recipe)
        return { token: prev.token, rows: [...rest, row] }
      })
      return row
    },
    [token],
  )

  const value = useMemo<ClaimContextValue>(
    () => ({
      rows: roster.rows,
      claimOf: (slug: string) => roster.rows.find((row) => row.claim.recipe === slug),
      claim,
    }),
    [roster.rows, claim],
  )

  return <ClaimContext.Provider value={value}>{children}</ClaimContext.Provider>
}
