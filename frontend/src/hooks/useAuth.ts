import { createContext, useContext } from 'react'
import type { User } from '@/lib/types'

export interface OrgState {
  id: string
  name: string
  plan: string
  members: { user_id: string; email: string; role: string }[]
  myRole: string
}

export interface AuthContextValue {
  user: User | null
  token: string | null
  login: () => Promise<void>
  logout: (opts?: { returnTo?: string }) => void
  isAuthenticated: boolean
  tokenLoading: boolean
  needsOrg: boolean
  org: OrgState | null
  refreshOrg: () => Promise<void>
}

export const AuthContext = createContext<AuthContextValue>({
  user: null,
  token: null,
  login: async () => {},
  logout: () => { },
  isAuthenticated: false,
  tokenLoading: false,
  needsOrg: false,
  org: null,
  refreshOrg: async () => {},
})

export function useAuth() {
  return useContext(AuthContext)
}
