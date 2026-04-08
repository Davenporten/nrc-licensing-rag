import { useEffect } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useAuth0 } from '@auth0/auth0-react'
import { useAuth } from '@/hooks/useAuth'

export function LoginPage() {
  const { login, logout, isAuthenticated } = useAuth()
  const { error, loginWithRedirect } = useAuth0()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()

  useEffect(() => {
    if (isAuthenticated) navigate('/')
  }, [isAuthenticated, navigate])

  // After logout redirect, auto-trigger login with account picker
  useEffect(() => {
    if (searchParams.get('switch') === 'true') {
      loginWithRedirect({ authorizationParams: { prompt: 'select_account' } })
    }
  }, [searchParams, loginWithRedirect])

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50">
      <div className="w-full max-w-md">
        <div className="bg-white shadow rounded-lg p-8 space-y-6">
          <div>
            <p className="text-sm text-gray-500">Sign in to continue</p>
          </div>

          {error && (
            <div className="text-sm text-red-600 bg-red-50 border border-red-200 rounded px-3 py-2 space-y-2">
              <p>{error.message}</p>
              <button
                onClick={() => logout({ returnTo: window.location.origin + '/login?switch=true' })}
                className="underline text-red-600 hover:text-red-800"
              >
                Try a different account
              </button>
            </div>
          )}

          <button
            onClick={() => login()}
            className="w-full bg-blue-600 text-white rounded py-2 text-sm font-medium hover:bg-blue-700"
          >
            Continue with Auth0
          </button>
        </div>
      </div>
    </div>
  )
}
