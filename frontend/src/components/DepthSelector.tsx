import { cn } from '@/lib/utils'

const OPTIONS = [
  { value: 'quick', label: 'Quick', desc: 'Fast overview (~2-4k tokens)' },
  { value: 'standard', label: 'Standard', desc: 'Balanced depth (~4-8k tokens)' },
  { value: 'detailed', label: 'Detailed', desc: 'Comprehensive (~8-16k tokens)' },
] as const

type Depth = 'quick' | 'standard' | 'detailed'

interface Props {
  value: Depth
  onChange: (depth: Depth) => void
}

export function DepthSelector({ value, onChange }: Props) {
  return (
    <div className="flex gap-2">
      {OPTIONS.map(opt => (
        <button
          key={opt.value}
          type="button"
          onClick={() => onChange(opt.value)}
          className={cn(
            'flex-1 rounded-lg border px-4 py-3 text-left transition-colors',
            value === opt.value
              ? 'border-blue-500 bg-blue-50'
              : 'border-gray-200 hover:border-gray-300',
          )}
        >
          <div className="text-sm font-medium">{opt.label}</div>
          <div className="text-xs text-gray-500 mt-0.5">{opt.desc}</div>
        </button>
      ))}
    </div>
  )
}
