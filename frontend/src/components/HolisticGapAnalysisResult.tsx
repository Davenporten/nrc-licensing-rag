import { useState } from 'react'
import type { HolisticAnalysisResult, SectionAnalysis, AnalysisResult } from '@/lib/types'
import { GapAnalysisResult } from '@/components/GapAnalysisResult'
import { cn, formatDate, severityColor, statusColor } from '@/lib/utils'
import { submitDeepDive, getJob } from '@/lib/api'

interface Props {
  result: HolisticAnalysisResult
}

type DeepDiveState =
  | { status: 'idle' }
  | { status: 'loading'; jobId: string }
  | { status: 'done'; result: AnalysisResult }
  | { status: 'error'; message: string }

export function HolisticGapAnalysisResult({ result }: Props) {
  const sorted = [...(result.sections ?? [])].sort((a, b) => b.overall_score - a.overall_score)
  const [activeSection, setActiveSection] = useState(sorted[0]?.srp_section ?? '')
  const [deepDiveStates, setDeepDiveStates] = useState<Record<string, DeepDiveState>>({})

  const setDeepDive = (section: string, state: DeepDiveState) =>
    setDeepDiveStates(prev => ({ ...prev, [section]: state }))

  const handleDeepDive = async (section: string) => {
    if (!result.job_id) return
    setDeepDive(section, { status: 'loading', jobId: '' })
    try {
      const res = await submitDeepDive(result.job_id, section)
      setDeepDive(section, { status: 'loading', jobId: res.job_id })
      pollDeepDive(section, res.job_id)
    } catch (err) {
      setDeepDive(section, { status: 'error', message: err instanceof Error ? err.message : 'Failed' })
    }
  }

  const pollDeepDive = (section: string, jobId: string) => {
    const interval = setInterval(async () => {
      try {
        const job = await getJob(jobId)
        if (job.status === 'DONE' && job.result) {
          clearInterval(interval)
          setDeepDive(section, { status: 'done', result: job.result as AnalysisResult })
        } else if (job.status === 'FAILED') {
          clearInterval(interval)
          setDeepDive(section, { status: 'error', message: job.error ?? 'Deep dive failed' })
        }
      } catch {
        clearInterval(interval)
        setDeepDive(section, { status: 'error', message: 'Polling failed' })
      }
    }, 3000)
  }

  const activeSection_ = sorted.find(s => s.srp_section === activeSection)

  const maxScore = sorted.length > 0 ? Math.max(...sorted.map(s => s.overall_score)) : 0
  const lowConfidence = sorted.length > 0 && maxScore <= 4

  return (
    <div className="space-y-4">
      <div>
        <h2 className="text-xl font-semibold">{result.title ?? 'Holistic Gap Analysis'}</h2>
        <p className="text-sm text-gray-500">
          {formatDate(result.created_at)} · {sorted.length} section{sorted.length !== 1 ? 's' : ''} detected
        </p>
      </div>

      {lowConfidence && (
        <div className="flex gap-3 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
          <span className="mt-0.5 shrink-0">⚠</span>
          <div>
            <p className="font-medium">Results may not reflect your document's primary focus.</p>
            <p className="mt-0.5 text-amber-700">
              Auto-detection works best for broad documents. If this document covers a specific topic or section,
              adding focus areas (e.g. <span className="font-mono">4.2</span>, <span className="font-mono">50.46</span>) will produce significantly more accurate results.
            </p>
          </div>
        </div>
      )}

      {/* Section tab bar */}
      <div className="flex flex-wrap gap-2 border-b pb-2">
        {sorted.map(s => {
          const scoreColor =
            s.overall_score >= 8 ? 'bg-green-100 text-green-700' :
            s.overall_score >= 5 ? 'bg-yellow-100 text-yellow-700' : 'bg-red-100 text-red-700'
          const ddState = deepDiveStates[s.srp_section]
          return (
            <button
              key={s.srp_section}
              onClick={() => setActiveSection(s.srp_section)}
              className={cn(
                'flex items-center gap-1.5 px-3 py-1.5 rounded-full text-sm font-medium border transition-colors',
                activeSection === s.srp_section
                  ? 'border-blue-500 bg-blue-50 text-blue-700'
                  : 'border-gray-200 hover:border-gray-400 text-gray-700'
              )}
            >
              <span>{s.srp_section}</span>
              <span className={cn('text-xs px-1.5 py-0.5 rounded-full font-bold', scoreColor)}>
                {s.overall_score}/10
              </span>
              {ddState?.status === 'done' && (
                <span className="text-xs bg-purple-100 text-purple-700 px-1.5 py-0.5 rounded-full font-bold">
                  ✦
                </span>
              )}
            </button>
          )
        })}
      </div>

      {/* Section detail */}
      {activeSection_ && (
        <SectionDetail
          section={activeSection_}
          deepDiveState={deepDiveStates[activeSection_?.srp_section] ?? { status: 'idle' }}
          onDeepDive={() => handleDeepDive(activeSection_?.srp_section)}
          hasJobId={!!result.job_id}
        />
      )}
    </div>
  )
}

interface SectionDetailProps {
  section: SectionAnalysis
  deepDiveState: DeepDiveState
  onDeepDive: () => void
  hasJobId: boolean
}

function SectionDetail({ section, deepDiveState, onDeepDive, hasJobId }: SectionDetailProps) {
  const [subTab, setSubTab] = useState<'overview' | 'deep_dive'>('overview')

  return (
    <div className="space-y-4">
      {/* Sub-tab bar */}
      <div className="flex items-center gap-1 border-b">
        <SubTabButton active={subTab === 'overview'} onClick={() => setSubTab('overview')}>
          Overview
        </SubTabButton>
        <SubTabButton active={subTab === 'deep_dive'} onClick={() => setSubTab('deep_dive')}>
          Deep Dive
          {deepDiveState.status === 'done' && (
            <span className="ml-1 text-xs bg-purple-100 text-purple-700 px-1.5 py-0.5 rounded-full">new</span>
          )}
        </SubTabButton>
      </div>

      {subTab === 'overview' && <OverviewAnalysis section={section} />}

      {subTab === 'deep_dive' && (
        <div>
          {deepDiveState.status === 'idle' && (
            <div className="text-center py-10 space-y-3">
              <p className="text-sm text-gray-500">
                Run a thorough deep dive analysis on just this section.
              </p>
              <button
                onClick={onDeepDive}
                disabled={!hasJobId}
                className="bg-purple-600 text-white px-5 py-2 rounded font-medium text-sm hover:bg-purple-700 disabled:opacity-50"
              >
                Run Deep Dive →
              </button>
            </div>
          )}

          {deepDiveState.status === 'loading' && (
            <div className="text-center py-10 space-y-2">
              <div className="animate-spin w-6 h-6 border-2 border-purple-500 border-t-transparent rounded-full mx-auto" />
              <p className="text-sm text-gray-500">Analyzing {section.srp_section}…</p>
            </div>
          )}

          {deepDiveState.status === 'error' && (
            <div className="text-center py-8 space-y-3">
              <p className="text-sm text-red-600">{deepDiveState.message}</p>
              <button
                onClick={onDeepDive}
                className="text-sm text-purple-600 underline"
              >
                Retry
              </button>
            </div>
          )}

          {deepDiveState.status === 'done' && (
            <GapAnalysisResult result={deepDiveState.result} />
          )}
        </div>
      )}
    </div>
  )
}

function SubTabButton({ active, onClick, children }: { active: boolean; onClick: () => void; children: React.ReactNode }) {
  return (
    <button
      onClick={onClick}
      className={cn(
        'px-4 py-2 text-sm font-medium border-b-2 -mb-px transition-colors',
        active
          ? 'border-blue-500 text-blue-700'
          : 'border-transparent text-gray-500 hover:text-gray-700'
      )}
    >
      {children}
    </button>
  )
}

function OverviewAnalysis({ section }: { section: SectionAnalysis }) {
  const scoreColor =
    section.overall_score >= 8 ? 'text-green-600' :
    section.overall_score >= 5 ? 'text-yellow-600' : 'text-red-600'

  return (
    <div className="space-y-5">
      <div className="flex items-start justify-between">
        <div>
          <h3 className="font-semibold text-lg">Section {section.srp_section}</h3>
          {section.relevance_score > 0 && (
            <p className="text-xs text-gray-400 mt-0.5">
              Relevance score: {(section.relevance_score * 100).toFixed(0)}%
            </p>
          )}
        </div>
        <div className="text-center">
          <div className={cn('text-4xl font-bold', scoreColor)}>{section.overall_score}</div>
          <div className="text-xs text-gray-500">/ 10</div>
        </div>
      </div>

      <section>
        <h4 className="font-medium mb-2">Coverage ({section.coverage?.length ?? 0} requirements)</h4>
        <div className="space-y-1">
          {section.coverage?.map((item, i) => (
            <div key={i} className="flex items-start gap-2 text-sm p-2 rounded hover:bg-gray-50">
              <span className={cn('px-2 py-0.5 rounded text-xs font-medium shrink-0', statusColor(item.status))}>
                {item.status}
              </span>
              <div>
                <p className="font-medium">{item.requirement}</p>
                {item.evidence && <p className="text-gray-500 text-xs mt-0.5">{item.evidence}</p>}
              </div>
            </div>
          ))}
        </div>
      </section>

      {section.gaps?.length > 0 && (
        <section>
          <h4 className="font-medium mb-2">Gaps ({section.gaps.length})</h4>
          <div className="space-y-2">
            {section.gaps.map((gap, i) => (
              <div key={i} className="border rounded p-3 space-y-1">
                <div className="flex items-center gap-2">
                  <span className={cn('px-2 py-0.5 rounded text-xs font-medium', severityColor(gap.severity))}>
                    {gap.severity}
                  </span>
                  <span className="text-sm font-medium">{gap.requirement}</span>
                </div>
                <p className="text-sm text-gray-600">{gap.details}</p>
              </div>
            ))}
          </div>
        </section>
      )}

      {section.recommendations?.length > 0 && (
        <section>
          <h4 className="font-medium mb-2">Recommendations</h4>
          <ol className="space-y-2">
            {section.recommendations
              .sort((a, b) => a.priority - b.priority)
              .map((rec, i) => (
                <li key={i} className="flex gap-3 text-sm">
                  <span className="w-6 h-6 rounded-full bg-blue-100 text-blue-700 flex items-center justify-center text-xs font-bold shrink-0">
                    {rec.priority}
                  </span>
                  <div>
                    <p>{rec.description}</p>
                    {rec.reference && <p className="text-xs text-gray-500 mt-0.5">Ref: {rec.reference}</p>}
                  </div>
                </li>
              ))}
          </ol>
        </section>
      )}

      {section.sources_cited?.length > 0 && (
        <section>
          <h4 className="font-medium mb-1">Sources Cited</h4>
          <ul className="text-xs text-gray-500 space-y-0.5">
            {section.sources_cited.map((s, i) => <li key={i}>• {s}</li>)}
          </ul>
        </section>
      )}
    </div>
  )
}
