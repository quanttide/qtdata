import { createContext, useContext } from 'react'
import type { Claim } from './claims'

export interface ClaimContextValue {
  rows: Claim[]
  claimOf: (slug: string) => Claim | undefined
}

export const ClaimContext = createContext<ClaimContextValue | null>(null)

export function useClaims(): ClaimContextValue {
  const ctx = useContext(ClaimContext)
  if (!ctx) throw new Error('useClaims 必须在 ClaimProvider 内使用')
  return ctx
}
