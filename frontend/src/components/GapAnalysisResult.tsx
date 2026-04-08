import type { AnalysisResult } from '@/lib/types'
import { cn, formatDate, severityColor, statusColor } from '@/lib/utils'

interface Props {
  result: AnalysisResult
}

export function GapAnalysisResult({ result }: Props) {
  const scoreColor =
    result.overall_score >= 8 ? 'text-green-600' :
    result.overall_score >= 5 ? 'text-yellow-600' : 'text-red-600'

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <h2 className="text-xl font-semibold">{result.title ?? 'Gap Analysis Result'}</h2>
          <p className="text-sm text-gray-500">{formatDate(result.created_at)}</p>
        </div>
        <div className="text-center">
          <div className={cn('text-5xl font-bold', scoreColor)}>{result.overall_score}</div>
          <div className="text-xs text-gray-500">/ 10</div>
        </div>
      </div>

      {/* Coverage table */}
      <section>
        <h3 className="font-medium mb-2">Coverage ({result.coverage?.length ?? 0} requirements)</h3>
        <div className="space-y-1">
          {result.coverage?.map((item, i) => (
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

      {/* Gaps */}
      {result.gaps?.length > 0 && (
        <section>
          <h3 className="font-medium mb-2">Identified Gaps ({result.gaps.length})</h3>
          <div className="space-y-2">
            {result.gaps.map((gap, i) => (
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

      {/* Recommendations */}
      {result.recommendations?.length > 0 && (
        <section>
          <h3 className="font-medium mb-2">Recommendations</h3>
          <ol className="space-y-2">
            {result.recommendations
              .sort((a, b) => a.priority - b.priority)
              .map((rec, i) => (
                <li key={i} className="flex gap-3 text-sm">
                  <span className="w-6 h-6 rounded-full bg-blue-100 text-blue-700 flex items-center justify-center text-xs font-bold shrink-0">
                    {rec.priority}
                  </span>
                  <div>
                    <p>{rec.description}</p>
                    {rec.reference && (
                      <p className="text-xs text-gray-500 mt-0.5">Ref: {rec.reference}</p>
                    )}
                  </div>
                </li>
              ))}
          </ol>
        </section>
      )}

      {/* Sources */}
      {result.sources_cited?.length > 0 && (
        <section>
          <h3 className="font-medium mb-1">Sources Cited</h3>
          <ul className="text-xs text-gray-500 space-y-0.5">
            {result.sources_cited.map((s, i) => <li key={i}>• {s}</li>)}
          </ul>
        </section>
      )}
    </div>
  )
}
