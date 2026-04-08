import { useState } from 'react'
import { inviteMember, ApiError } from '@/lib/api'
import { useAuth } from '@/hooks/useAuth'

export function TeamPage() {
  const { org, refreshOrg } = useAuth()
  const [email, setEmail] = useState('')
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const isAdmin = org?.myRole === 'admin'

  const handleInvite = async (e: React.FormEvent) => {
    e.preventDefault()
    setMessage('')
    setError('')
    setLoading(true)
    try {
      await inviteMember(email.trim())
      setMessage(`Invite sent to ${email.trim()}. They'll join automatically on first login.`)
      setEmail('')
      await refreshOrg()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Something went wrong')
    } finally {
      setLoading(false)
    }
  }

  if (!org) return null

  return (
    <div className="max-w-2xl mx-auto px-6 py-8 space-y-8">
      <div>
        <h1 className="text-xl font-semibold text-gray-900">{org.name}</h1>
        <p className="text-sm text-gray-500 capitalize">{org.plan} plan</p>
      </div>

      <section>
        <h2 className="text-sm font-medium text-gray-700 mb-3">Members</h2>
        <div className="border rounded-md divide-y">
          {org.members.map(m => (
            <div key={m.user_id} className="flex items-center justify-between px-4 py-3">
              <span className="text-sm text-gray-800">{m.email}</span>
              <span className="text-xs text-gray-400 capitalize">{m.role}</span>
            </div>
          ))}
        </div>
      </section>

      {isAdmin && (
        <section>
          <h2 className="text-sm font-medium text-gray-700 mb-3">Invite a teammate</h2>
          <p className="text-xs text-gray-500 mb-3">
            The invite is stored in the system. When they log in for the first time, they'll be added to your org automatically — no email needed.
          </p>
          <form onSubmit={handleInvite} className="flex gap-2">
            <input
              type="email"
              value={email}
              onChange={e => setEmail(e.target.value)}
              required
              placeholder="teammate@example.com"
              className="flex-1 border rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
            <button
              type="submit"
              disabled={loading || !email.trim()}
              className="bg-blue-600 text-white px-4 py-2 rounded-md text-sm font-medium hover:bg-blue-700 disabled:opacity-50"
            >
              {loading ? 'Sending…' : 'Invite'}
            </button>
          </form>
          {message && <p className="text-sm text-green-600 mt-2">{message}</p>}
          {error && <p className="text-sm text-red-600 mt-2">{error}</p>}
        </section>
      )}
    </div>
  )
}
