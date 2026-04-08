import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { SRPSectionPicker } from '@/components/SRPSectionPicker'
import { DepthSelector } from '@/components/DepthSelector'
import { FileUpload } from '@/components/FileUpload'
import { useAnalysisMutation, useAnalysisFormMutation } from '@/hooks/useAnalysis'

export function AnalyzePage() {
  const navigate = useNavigate()
  const [sections, setSections] = useState<string[]>([])
  const [content, setContent] = useState('')
  const [depth, setDepth] = useState<'quick' | 'standard' | 'detailed'>('standard')
  const [title, setTitle] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [error, setError] = useState('')

  const jsonMutation = useAnalysisMutation()
  const formMutation = useAnalysisFormMutation()
  const isPending = jsonMutation.isPending || formMutation.isPending

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')

    if (!content && !file) {
      setError('Provide text content or upload a file.')
      return
    }

    try {
      let jobId: string

      if (file) {
        const form = new FormData()
        sections.forEach(s => form.append('srp_sections', s))
        form.set('depth', depth)
        form.set('title', title)
        form.set('file', file)
        const res = await formMutation.mutateAsync(form)
        jobId = res.job_id
      } else {
        const req = sections.length > 0
          ? { srp_sections: sections, content, depth, title }
          : { content, depth, title }
        const res = await jsonMutation.mutateAsync(req)
        jobId = res.job_id
      }

      navigate(`/jobs/${jobId}`)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Submission failed')
    }
  }

  return (
    <div className="max-w-3xl mx-auto p-6 space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Gap Analysis</h1>
        <p className="text-gray-500 text-sm mt-1">
          Identify missing data and studies before writing your FSAR
        </p>
      </div>

      <form onSubmit={handleSubmit} className="space-y-5">
        {/* Title */}
        <div>
          <label className="block text-sm font-medium mb-1">Title (optional)</label>
          <input
            type="text"
            value={title}
            onChange={e => setTitle(e.target.value)}
            placeholder="e.g. Seismic Site Study — Section 2.5"
            className="w-full border rounded px-3 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-blue-400"
          />
        </div>

        {/* Focus Areas */}
        <div>
          <label className="block text-sm font-medium mb-1">Focus Areas <span className="text-gray-400 font-normal">(optional — leave blank to auto-detect)</span></label>
          <SRPSectionPicker value={sections} onChange={setSections} />
        </div>

        {/* Depth */}
        <div>
          <label className="block text-sm font-medium mb-2">Analysis Depth</label>
          <DepthSelector value={depth} onChange={setDepth} />
        </div>

        {/* Content */}
        <div>
          <label className="block text-sm font-medium mb-1">Research Data / Study Text</label>
          <textarea
            value={content}
            onChange={e => setContent(e.target.value)}
            rows={8}
            placeholder="Paste your site characterization data, technical studies, or research reports here..."
            className="w-full border rounded px-3 py-2 text-sm font-mono focus:outline-none focus:ring-1 focus:ring-blue-400"
          />
        </div>

        {/* File upload */}
        <div>
          <label className="block text-sm font-medium mb-1">Or Upload a File</label>
          <FileUpload onFile={setFile} />
          {file && (
            <p className="text-xs text-gray-500 mt-1">
              File selected: {file.name} — will override text box above.
            </p>
          )}
        </div>

        {error && <p className="text-sm text-red-600">{error}</p>}

        <button
          type="submit"
          disabled={isPending}
          className="w-full bg-blue-600 text-white rounded py-2.5 font-medium hover:bg-blue-700 disabled:opacity-50"
        >
          {isPending ? 'Submitting...' : 'Run Gap Analysis →'}
        </button>
      </form>
    </div>
  )
}
