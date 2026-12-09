import { createContext, useContext } from 'react'
import type { ClaimRow } from './claims'

export interface ClaimContextValue {
  rows: ClaimRow[]
  claimOf: (slug: string) => ClaimRow | undefined
  claim: (input: {
    recipe: string
    org: string
    source: string
    compute: string
    output: string
  }) => Promise<ClaimRow>
}

export const ClaimContext = createContext<ClaimContextValue | null>(null)

export function useClaims(): ClaimContextValue {
  const ctx = useContext(ClaimContext)
  if (!ctx) throw new Error('useClaims 必须在 ClaimProvider 内使用')
  return ctx
}
