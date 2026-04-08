import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { listJobs } from '@/lib/api'
import { formatDate } from '@/lib/utils'
import { useAuth } from '@/hooks/useAuth'

export function DashboardPage() {
  const { user } = useAuth()
  const { data, isLoading } = useQuery({
    queryKey: ['jobs', 'recent'],
    queryFn: () => listJobs({ limit: 5 }),
    refetchInterval: 10_000,
  })

  return (
    <div className="max-w-4xl mx-auto p-6 space-y-6">
      {/* Welcome */}
      <div>
        <h1 className="text-2xl font-bold">Welcome{user ? `, ${user.email}` : ''}</h1>
        <p className="text-gray-500 text-sm mt-1">NRC COL Gap Analysis System</p>
      </div>

      {/* Quick actions */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <Link
          to="/analyze"
          className="block border rounded-lg p-5 hover:border-blue-400 hover:bg-blue-50 transition-colors"
        >
          <div className="text-xl mb-1">📋</div>
          <h2 className="font-semibold">Gap Analysis</h2>
          <p className="text-sm text-gray-500 mt-1">
            Identify missing data and studies before writing your FSAR
          </p>
        </Link>

        <Link
          to="/assess"
          className="block border rounded-lg p-5 hover:border-green-400 hover:bg-green-50 transition-colors"
        >
          <div className="text-xl mb-1">🔬</div>
          <h2 className="font-semibold">FSAR Strength Assessment</h2>
          <p className="text-sm text-gray-500 mt-1">
            Predict NRC RAI likelihood for an FSAR section
          </p>
        </Link>
      </div>

      {/* Recent jobs */}
      <div>
        <div className="flex items-center justify-between mb-3">
          <h2 className="font-semibold">Recent Jobs</h2>
          <Link to="/history" className="text-sm text-blue-600 hover:underline">View all</Link>
        </div>

        {isLoading ? (
          <p className="text-sm text-gray-400">Loading...</p>
        ) : data?.jobs?.length === 0 ? (
          <p className="text-sm text-gray-400">No jobs yet. Start an analysis above.</p>
        ) : (
          <div className="space-y-2">
            {data?.jobs?.map(job => (
              <Link
                key={job.id}
                to={`/jobs/${job.id}`}
                className="flex items-center justify-between border rounded p-3 hover:bg-gray-50 text-sm"
              >
                <div>
                  <span className="font-medium capitalize">{job.type}</span>
                  <span className="text-gray-400 ml-2 text-xs">{job.id.slice(0, 8)}…</span>
                </div>
                <div className="flex items-center gap-3">
                  <span className={`text-xs font-medium px-2 py-0.5 rounded-full ${statusBadge(job.status)}`}>
                    {job.status}
                  </span>
                  <span className="text-gray-400 text-xs">{formatDate(job.created_at)}</span>
                </div>
              </Link>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

function statusBadge(status: string) {
  switch (status) {
    case 'DONE': return 'bg-green-100 text-green-700'
    case 'FAILED': return 'bg-red-100 text-red-700'
    case 'PROCESSING': return 'bg-blue-100 text-blue-700'
    default: return 'bg-gray-100 text-gray-700'
  }
}
