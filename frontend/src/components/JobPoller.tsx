import { useEffect } from 'react'
import { useJob } from '@/hooks/useJob'
import type { Job } from '@/lib/types'

interface Props {
  jobId: string
  onDone?: (job: Job) => void
  onFailed?: (job: Job) => void
}

const STEPS = ['PENDING', 'PROCESSING', 'DONE'] as const

export function JobPoller({ jobId, onDone, onFailed }: Props) {
  const { data: job, isLoading, error } = useJob(jobId)

  useEffect(() => {
    if (!job) return
    if (job.status === 'DONE') onDone?.(job)
    if (job.status === 'FAILED') onFailed?.(job)
  }, [job?.status])

  if (isLoading && !job) {
    return (
      <div className="flex items-center gap-2 text-gray-500 text-sm">
        <Spinner /> Starting job...
      </div>
    )
  }

  if (error) {
    return <p className="text-red-600 text-sm">Failed to check job status.</p>
  }

  if (!job) return null

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-3">
        {job.status !== 'DONE' && job.status !== 'FAILED' && <Spinner />}
        <span className="text-sm font-medium">
          {job.status === 'DONE' && '✓ Analysis complete'}
          {job.status === 'FAILED' && '✗ Analysis failed'}
          {job.status === 'PENDING' && 'Queued — waiting for a worker...'}
          {job.status === 'PROCESSING' && 'Running — calling LLM and retrieving regulations...'}
        </span>
      </div>

      {/* Progress stepper */}
      <div className="flex items-center gap-1">
        {STEPS.map((step, i) => {
          const stepIdx = STEPS.indexOf(job.status as typeof STEPS[number])
          const done = stepIdx > i || job.status === 'DONE'
          const active = stepIdx === i
          return (
            <div key={step} className="flex items-center gap-1">
              <div className={`w-3 h-3 rounded-full ${done ? 'bg-green-500' : active ? 'bg-blue-500 animate-pulse' : 'bg-gray-200'}`} />
              <span className="text-xs text-gray-500">{step}</span>
              {i < STEPS.length - 1 && <div className="h-px w-4 bg-gray-200" />}
            </div>
          )
        })}
      </div>

      {job.status === 'FAILED' && job.error && (
        <p className="text-sm text-red-600 bg-red-50 rounded p-2">{job.error}</p>
      )}
    </div>
  )
}

function Spinner() {
  return (
    <div className="w-4 h-4 border-2 border-blue-500 border-t-transparent rounded-full animate-spin" />
  )
}
