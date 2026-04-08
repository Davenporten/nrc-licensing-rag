import type { StrengthAssessmentResult } from '@/lib/types'
import { cn, formatDate, qualityColor, severityColor } from '@/lib/utils'

interface Props {
  result: StrengthAssessmentResult
}

export function StrengthResult({ result }: Props) {
  const qColor = qualityColor(result.quality_label)
  const riskColor =
    result.rai_risk_percent >= 60 ? 'bg-red-500' :
    result.rai_risk_percent >= 30 ? 'bg-yellow-500' : 'bg-green-500'

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-start justify-between flex-wrap gap-4">
        <div>
          <h2 className="text-xl font-semibold">
            {result.title ?? `FSAR Assessment — Section ${result.srp_section}`}
          </h2>
          <p className="text-sm text-gray-500">{formatDate(result.created_at)}</p>
        </div>
        <div className="flex gap-6">
          {/* Strength score arc */}
          <div className="text-center">
            <div className={cn('text-4xl font-bold', qColor)}>{result.strength_score}</div>
            <div className="text-xs text-gray-500">Strength / 100</div>
            <div className={cn('text-sm font-medium mt-0.5', qColor)}>{result.quality_label}</div>
          </div>
          {/* RAI risk */}
          <div className="text-center">
            <div className="text-4xl font-bold text-gray-700">{result.rai_risk_percent}%</div>
            <div className="text-xs text-gray-500">RAI Risk</div>
          </div>
        </div>
      </div>

      {/* RAI risk bar */}
      <div>
        <p className="text-xs text-gray-500 mb-1">RAI likelihood</p>
        <div className="h-2 bg-gray-200 rounded-full overflow-hidden">
          <div
            className={cn('h-full rounded-full transition-all', riskColor)}
            style={{ width: `${result.rai_risk_percent}%` }}
          />
        </div>
      </div>

      {/* Risk indicators */}
      {result.rai_risk_indicators?.length > 0 && (
        <section>
          <h3 className="font-medium mb-2">Risk Indicators ({result.rai_risk_indicators.length})</h3>
          <div className="space-y-2">
            {result.rai_risk_indicators.map((ind, i) => (
              <div key={i} className="border rounded p-3 space-y-1">
                <div className="flex items-center gap-2">
                  <span className={cn('px-2 py-0.5 rounded text-xs font-medium', severityColor(ind.risk))}>
                    {ind.risk}
                  </span>
                  <span className="text-sm font-medium">{ind.pattern}</span>
                </div>
                {ind.details && <p className="text-xs text-gray-500">{ind.details}</p>}
                {ind.similar_rai && (
                  <p className="text-xs text-gray-400">Related RAI: {ind.similar_rai}</p>
                )}
              </div>
            ))}
          </div>
        </section>
      )}

      {/* Similar RAIs */}
      {result.similar_rais?.length > 0 && (
        <section>
          <h3 className="font-medium mb-2">Similar Historical RAIs</h3>
          <div className="space-y-2">
            {result.similar_rais.map((rai, i) => (
              <details key={i} className="border rounded">
                <summary className="p-3 cursor-pointer flex items-center justify-between text-sm">
                  <span className="font-medium">{rai.question_id}</span>
                  <span className="text-gray-500">{Math.round(rai.similarity * 100)}% similar</span>
                </summary>
                <div className="px-3 pb-3 text-sm text-gray-600 border-t pt-2">
                  <p>{rai.question_text}</p>
                  {rai.resolution && (
                    <p className="mt-1 text-xs text-green-700">Resolution: {rai.resolution}</p>
                  )}
                </div>
              </details>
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
    </div>
  )
}
