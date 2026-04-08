import { useAuth0 } from '@auth0/auth0-react'
import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '@/hooks/useAuth'

export function ProtectedRoute() {
  const { isLoading } = useAuth0()
  const { isAuthenticated, tokenLoading, needsOrg } = useAuth()
  const { pathname } = useLocation()

  if (isLoading || tokenLoading) return null
  if (!isAuthenticated) return <Navigate to="/login" replace />
  if (needsOrg && pathname !== '/create-org') return <Navigate to="/create-org" replace />
  return <Outlet />
}
