import { createContext, useContext } from 'react'
import type { Claim } from './claims'

export interface ClaimContextValue {
  rows: Claim[]
  claimOf: (slug: string) => Claim | undefined
  claim: (input: {
    recipe: string
    org: string
    source: string
    compute: string
    output: string
  }) => Promise<Claim>
}

export const ClaimContext = createContext<ClaimContextValue | null>(null)

export function useClaims(): ClaimContextValue {
  const ctx = useContext(ClaimContext)
  if (!ctx) throw new Error('useClaims 必须在 ClaimProvider 内使用')
  return ctx
}
