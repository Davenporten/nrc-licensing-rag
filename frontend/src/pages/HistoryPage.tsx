import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { listJobs } from '@/lib/api'
import { formatDate } from '@/lib/utils'

const PAGE_SIZE = 20

export function HistoryPage() {
  const [offset, setOffset] = useState(0)
  const [type, setType] = useState<string>('')

  const { data, isLoading } = useQuery({
    queryKey: ['jobs', { offset, type }],
    queryFn: () => listJobs({ limit: PAGE_SIZE, offset, type: type || undefined }),
    refetchInterval: 30_000,
  })

  const jobs = data?.jobs ?? []
  const total = data?.total ?? 0

  return (
    <div className="max-w-5xl mx-auto p-6 space-y-5">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Job History</h1>
        <div className="flex gap-2">
          {['', 'analysis', 'assessment'].map(t => (
            <button
              key={t}
              onClick={() => { setType(t); setOffset(0) }}
              className={`px-3 py-1 rounded-full text-sm border transition-colors ${
                type === t ? 'bg-blue-600 text-white border-blue-600' : 'bg-white text-gray-700 border-gray-300 hover:border-blue-400'
              }`}
            >
              {t === '' ? 'All' : t}
            </button>
          ))}
        </div>
      </div>

      {isLoading ? (
        <p className="text-gray-400 text-sm">Loading...</p>
      ) : jobs.length === 0 ? (
        <p className="text-gray-400 text-sm">No jobs found.</p>
      ) : (
        <div className="border rounded-lg overflow-hidden">
          <table className="w-full text-sm">
            <thead className="bg-gray-50 border-b">
              <tr>
                <th className="text-left px-4 py-2 font-medium text-gray-600">ID</th>
                <th className="text-left px-4 py-2 font-medium text-gray-600">Type</th>
                <th className="text-left px-4 py-2 font-medium text-gray-600">Status</th>
                <th className="text-left px-4 py-2 font-medium text-gray-600">Created</th>
                <th className="text-left px-4 py-2 font-medium text-gray-600">Action</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {jobs.map(job => (
                <tr key={job.id} className="hover:bg-gray-50">
                  <td className="px-4 py-2 font-mono text-xs text-gray-500">{job.id.slice(0, 12)}…</td>
                  <td className="px-4 py-2 capitalize">{job.type}</td>
                  <td className="px-4 py-2">
                    <span className={`px-2 py-0.5 rounded-full text-xs font-medium ${statusBadge(job.status)}`}>
                      {job.status}
                    </span>
                  </td>
                  <td className="px-4 py-2 text-gray-500">{formatDate(job.created_at)}</td>
                  <td className="px-4 py-2">
                    <Link to={`/jobs/${job.id}`} className="text-blue-600 hover:underline">View</Link>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Pagination */}
      {total > PAGE_SIZE && (
        <div className="flex items-center gap-3 justify-center text-sm">
          <button
            onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}
            disabled={offset === 0}
            className="px-3 py-1 border rounded disabled:opacity-40"
          >
            Previous
          </button>
          <span className="text-gray-500">
            {offset + 1}–{Math.min(offset + PAGE_SIZE, total)} of {total}
          </span>
          <button
            onClick={() => setOffset(offset + PAGE_SIZE)}
            disabled={offset + PAGE_SIZE >= total}
            className="px-3 py-1 border rounded disabled:opacity-40"
          >
            Next
          </button>
        </div>
      )}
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
