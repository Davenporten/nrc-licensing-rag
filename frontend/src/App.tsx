import { BrowserRouter, Routes, Route, NavLink, useNavigate } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AuthProvider } from '@/components/AuthProvider'
import { ProtectedRoute } from '@/components/ProtectedRoute'
import { LoginPage } from '@/pages/LoginPage'
import { DashboardPage } from '@/pages/DashboardPage'
import { AnalyzePage } from '@/pages/AnalyzePage'
import { AssessPage } from '@/pages/AssessPage'
import { JobStatusPage } from '@/pages/JobStatusPage'
import { HistoryPage } from '@/pages/HistoryPage'
import { CreateOrgPage } from '@/pages/CreateOrgPage'
import { TeamPage } from '@/pages/TeamPage'
import { useAuth } from '@/hooks/useAuth'
import { cn } from '@/lib/utils'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 10_000,
      retry: 1,
    },
  },
})

function Nav() {
  const { user, org, logout, isAuthenticated } = useAuth()
  const navigate = useNavigate()

  return (
    <nav className="border-b bg-white px-6 py-3 flex items-center justify-between">
      <div className="flex items-center gap-6">
        <span className="font-bold text-gray-900">SMC</span>
        {isAuthenticated && [
          { to: '/', label: 'Dashboard' },
          { to: '/analyze', label: 'Gap Analysis' },
          { to: '/assess', label: 'FSAR Assess' },
          { to: '/history', label: 'History' },
          { to: '/team', label: 'Team' },
        ].map(link => (
          <NavLink
            key={link.to}
            to={link.to}
            end={link.to === '/'}
            className={({ isActive }) => cn(
              'text-sm transition-colors',
              isActive ? 'text-blue-600 font-medium' : 'text-gray-600 hover:text-gray-900',
            )}
          >
            {link.label}
          </NavLink>
        ))}
      </div>
      {isAuthenticated && (
        <div className="flex items-center gap-3">
          {org && <span className="text-xs text-gray-400">{org.name}</span>}
          <span className="text-xs text-gray-500">{user?.email}</span>
          <button
            onClick={() => { logout(); navigate('/login') }}
            className="text-xs text-gray-500 hover:text-red-600"
          >
            Sign out
          </button>
        </div>
      )}
    </nav>
  )
}

function AppRoutes() {
  return (
    <>
      <Nav />
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route element={<ProtectedRoute />}>
          <Route path="/create-org" element={<CreateOrgPage />} />
          <Route path="/" element={<DashboardPage />} />
          <Route path="/analyze" element={<AnalyzePage />} />
          <Route path="/assess" element={<AssessPage />} />
          <Route path="/jobs/:id" element={<JobStatusPage />} />
          <Route path="/history" element={<HistoryPage />} />
          <Route path="/team" element={<TeamPage />} />
        </Route>
      </Routes>
    </>
  )
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <BrowserRouter>
          <div className="min-h-screen bg-gray-50">
            <AppRoutes />
          </div>
        </BrowserRouter>
      </AuthProvider>
    </QueryClientProvider>
  )
}
