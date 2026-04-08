import { useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { JobPoller } from '@/components/JobPoller'
import { GapAnalysisResult } from '@/components/GapAnalysisResult'
import { HolisticGapAnalysisResult } from '@/components/HolisticGapAnalysisResult'
import { StrengthResult } from '@/components/StrengthResult'
import { HolisticStrengthResult } from '@/components/HolisticStrengthResult'
import type { Job, AnalysisResult, HolisticAnalysisResult, StrengthAssessmentResult, HolisticStrengthResult as HolisticStrengthResultType } from '@/lib/types'

export function JobStatusPage() {
  const { id } = useParams<{ id: string }>()
  const [doneJob, setDoneJob] = useState<Job | null>(null)

  if (!id) {
    return <p className="p-6 text-red-600">Invalid job ID</p>
  }

  const handleDone = (job: Job) => setDoneJob(job)

  return (
    <div className="max-w-4xl mx-auto p-6 space-y-6">
      <div className="flex items-center gap-2 text-sm text-gray-500">
        <Link to="/" className="hover:underline">Dashboard</Link>
        <span>/</span>
        <span>Job {id.slice(0, 8)}…</span>
      </div>

      <h1 className="text-2xl font-bold">Job Status</h1>

      <div className="border rounded-lg p-5">
        <JobPoller jobId={id} onDone={handleDone} />
      </div>

      {/* Show result inline once done */}
      {doneJob?.status === 'DONE' && doneJob.result && (
        <div className="border rounded-lg p-5">
          {doneJob.type === 'analysis' || doneJob.type === 'deep_dive' ? (
            <GapAnalysisResult result={doneJob.result as AnalysisResult} />
          ) : doneJob.type === 'holistic_analysis' ? (
            <HolisticGapAnalysisResult result={doneJob.result as HolisticAnalysisResult} />
          ) : doneJob.type === 'holistic_assessment' ? (
            <HolisticStrengthResult result={doneJob.result as HolisticStrengthResultType} />
          ) : (
            <StrengthResult result={doneJob.result as StrengthAssessmentResult} />
          )}
        </div>
      )}

      <div className="text-sm text-gray-500">
        Job ID: <code className="bg-gray-100 px-1 rounded">{id}</code>
      </div>
    </div>
  )
}
