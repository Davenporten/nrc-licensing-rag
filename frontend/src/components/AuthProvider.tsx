import { useEffect, useState, useCallback, type ReactNode } from 'react'
import { useAuth0 } from '@auth0/auth0-react'
import { AuthContext, type AuthContextValue, type OrgState } from '@/hooks/useAuth'
import { getOrg } from '@/lib/api'
import type { User } from '@/lib/types'

export function AuthProvider({ children }: { children: ReactNode }) {
  const { isAuthenticated, user: auth0User, getAccessTokenSilently, loginWithRedirect, logout: auth0Logout } = useAuth0()
  const [token, setToken] = useState<string | null>(null)
  const [tokenLoading, setTokenLoading] = useState(false)
  const [needsOrg, setNeedsOrg] = useState(false)
  const [org, setOrg] = useState<OrgState | null>(null)

  const fetchOrg = useCallback(async () => {
    try {
      const data = await getOrg()
      if (data.needs_org) {
        setNeedsOrg(true)
        setOrg(null)
      } else if (data.id) {
        setNeedsOrg(false)
        // figure out my role from the members list
        const myMember = data.members?.find(m => m.email === auth0User?.email?.toLowerCase())
        setOrg({
          id: data.id,
          name: data.name ?? '',
          plan: data.plan ?? '',
          members: data.members ?? [],
          myRole: myMember?.role ?? 'member',
        })
      }
    } catch {
      // network error — don't wipe existing org state
    }
  }, [auth0User?.email])

  // Fetch access token whenever Auth0 says we're authenticated
  useEffect(() => {
    if (!isAuthenticated) {
      setToken(null)
      setTokenLoading(false)
      setNeedsOrg(false)
      setOrg(null)
      localStorage.removeItem('access_token')
      return
    }
    setTokenLoading(true)
    getAccessTokenSilently()
      .then(t => {
        setToken(t)
        localStorage.setItem('access_token', t)
      })
      .catch(() => {
        setToken(null)
        localStorage.removeItem('access_token')
      })
      .finally(() => setTokenLoading(false))
  }, [isAuthenticated, getAccessTokenSilently])

  // Fetch org state once we have a token
  useEffect(() => {
    if (token) {
      fetchOrg()
    }
  }, [token, fetchOrg])

  const user: User | null = isAuthenticated && auth0User ? {
    id: auth0User.sub ?? '',
    email: auth0User.email ?? '',
    orgId: org?.id ?? '',
    roles: [],
  } : null

  const login = async () => { await loginWithRedirect() }

  const logout = (opts?: { returnTo?: string }) => {
    localStorage.removeItem('access_token')
    auth0Logout({ logoutParams: { returnTo: opts?.returnTo ?? window.location.origin } })
  }

  const value: AuthContextValue = {
    user,
    token,
    login,
    logout,
    isAuthenticated: !!user && !!token,
    tokenLoading,
    needsOrg,
    org,
    refreshOrg: fetchOrg,
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
