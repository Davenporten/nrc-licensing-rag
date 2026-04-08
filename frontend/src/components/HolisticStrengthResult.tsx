import { useState } from 'react'
import type { HolisticStrengthResult, SectionStrengthResult } from '@/lib/types'
import { cn, formatDate, qualityColor, severityColor } from '@/lib/utils'

interface Props {
  result: HolisticStrengthResult
}

export function HolisticStrengthResult({ result }: Props) {
  const sorted = [...(result.sections ?? [])].sort((a, b) => b.strength_score - a.strength_score)
  const [activeSection, setActiveSection] = useState(sorted[0]?.srp_section ?? '')

  const activeSection_ = sorted.find(s => s.srp_section === activeSection)

  return (
    <div className="space-y-4">
      <div>
        <h2 className="text-xl font-semibold">{result.title ?? 'FSAR Strength Assessment'}</h2>
        <p className="text-sm text-gray-500">
          {formatDate(result.created_at)} · {sorted.length} section{sorted.length !== 1 ? 's' : ''} detected
        </p>
      </div>

      {/* Section tab bar */}
      <div className="flex flex-wrap gap-2 border-b pb-2">
        {sorted.map(s => {
          const qColor =
            s.strength_score >= 70 ? 'bg-green-100 text-green-700' :
            s.strength_score >= 40 ? 'bg-yellow-100 text-yellow-700' : 'bg-red-100 text-red-700'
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
              <span className={cn('text-xs px-1.5 py-0.5 rounded-full font-bold', qColor)}>
                {s.strength_score}
              </span>
            </button>
          )
        })}
      </div>

      {activeSection_ && <SectionDetail section={activeSection_} />}
    </div>
  )
}

function SectionDetail({ section }: { section: SectionStrengthResult }) {
  const qColor = qualityColor(section.quality_label)
  const riskColor =
    section.rai_risk_percent >= 60 ? 'bg-red-500' :
    section.rai_risk_percent >= 30 ? 'bg-yellow-500' : 'bg-green-500'

  return (
    <div className="space-y-5">
      {/* Scores */}
      <div className="flex items-start justify-between flex-wrap gap-4">
        <div>
          <h3 className="font-semibold text-lg">Section {section.srp_section}</h3>
          {section.relevance_score > 0 && (
            <p className="text-xs text-gray-400 mt-0.5">
              Relevance score: {(section.relevance_score * 100).toFixed(0)}%
            </p>
          )}
        </div>
        <div className="flex gap-6">
          <div className="text-center">
            <div className={cn('text-4xl font-bold', qColor)}>{section.strength_score}</div>
            <div className="text-xs text-gray-500">Strength / 100</div>
            <div className={cn('text-sm font-medium mt-0.5', qColor)}>{section.quality_label}</div>
          </div>
          <div className="text-center">
            <div className="text-4xl font-bold text-gray-700">{section.rai_risk_percent}%</div>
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
            style={{ width: `${section.rai_risk_percent}%` }}
          />
        </div>
      </div>

      {/* Risk indicators */}
      {section.rai_risk_indicators?.length > 0 && (
        <section>
          <h4 className="font-medium mb-2">Risk Indicators ({section.rai_risk_indicators.length})</h4>
          <div className="space-y-2">
            {section.rai_risk_indicators.map((ind, i) => (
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
      {section.similar_rais?.length > 0 && (
        <section>
          <h4 className="font-medium mb-2">Similar Historical RAIs</h4>
          <div className="space-y-2">
            {section.similar_rais.map((rai, i) => (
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
