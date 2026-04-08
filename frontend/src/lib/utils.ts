import { type ClassValue, clsx } from 'clsx'
import { twMerge } from 'tailwind-merge'

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleString()
}

export function scoreColor(score: number, max = 100): string {
  const pct = (score / max) * 100
  if (pct >= 75) return 'text-green-600'
  if (pct >= 50) return 'text-yellow-600'
  return 'text-red-600'
}

export function severityColor(severity: string): string {
  switch (severity) {
    case 'HIGH': return 'bg-red-100 text-red-800'
    case 'MEDIUM': return 'bg-yellow-100 text-yellow-800'
    case 'LOW': return 'bg-blue-100 text-blue-800'
    default: return 'bg-gray-100 text-gray-800'
  }
}

export function statusColor(status: string): string {
  switch (status) {
    case 'ADDRESSED': return 'bg-green-100 text-green-800'
    case 'PARTIAL': return 'bg-yellow-100 text-yellow-800'
    case 'MISSING': return 'bg-red-100 text-red-800'
    default: return 'bg-gray-100 text-gray-800'
  }
}

export function qualityColor(label: string): string {
  switch (label) {
    case 'STRONG': return 'text-green-600'
    case 'ADEQUATE': return 'text-yellow-600'
    case 'WEAK': return 'text-red-600'
    default: return 'text-gray-600'
  }
}
