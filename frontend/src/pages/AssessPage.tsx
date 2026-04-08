import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { DepthSelector } from '@/components/DepthSelector'
import { FileUpload } from '@/components/FileUpload'
import { useAssessmentMutation, useAssessmentFormMutation } from '@/hooks/useAssessment'

const COMMON_SECTIONS = ['2.1', '4.2', '4.3', '4.4', '5.2', '5.3', '6.2', '6.3', '7.1', '15.0']

export function AssessPage() {
  const navigate = useNavigate()
  const [section, setSection] = useState('')
  const [content, setContent] = useState('')
  const [depth, setDepth] = useState<'quick' | 'standard' | 'detailed'>('standard')
  const [title, setTitle] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [error, setError] = useState('')

  const jsonMutation = useAssessmentMutation()
  const formMutation = useAssessmentFormMutation()
  const isPending = jsonMutation.isPending || formMutation.isPending

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')

    // section is optional — no section = holistic auto-detect
    if (!content && !file) { setError('Provide text content or upload a file.'); return }

    try {
      let jobId: string

      if (file) {
        const form = new FormData()
        form.set('srp_section', section)
        form.set('depth', depth)
        form.set('title', title)
        form.set('file', file)
        const res = await formMutation.mutateAsync(form)
        jobId = res.job_id
      } else {
        const res = await jsonMutation.mutateAsync({ srp_section: section, content, depth, title })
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
        <h1 className="text-2xl font-bold">FSAR Strength Assessment</h1>
        <p className="text-gray-500 text-sm mt-1">
          Predict NRC RAI likelihood for an FSAR section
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
            placeholder="e.g. AP1000 Section 4.2 Fuel System"
            className="w-full border rounded px-3 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-green-400"
          />
        </div>

        {/* Focus Area */}
        <div>
          <label className="block text-sm font-medium mb-2">Focus Area <span className="text-gray-400 font-normal">(optional — omit to auto-detect)</span></label>
          <div className="flex flex-wrap gap-2 mb-2">
            {COMMON_SECTIONS.map(s => (
              <button
                key={s}
                type="button"
                onClick={() => setSection(s)}
                className={`px-3 py-1 rounded-full text-sm border transition-colors ${
                  section === s
                    ? 'bg-green-600 text-white border-green-600'
                    : 'bg-white text-gray-700 border-gray-300 hover:border-green-400'
                }`}
              >
                {s}
              </button>
            ))}
          </div>
          <input
            type="text"
            value={section}
            onChange={e => setSection(e.target.value)}
            placeholder="Or type any section or topic (e.g. 10.4, 50.46, RG-1.26)"
            className="w-full border rounded px-3 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-green-400"
          />
        </div>

        {/* Depth */}
        <div>
          <label className="block text-sm font-medium mb-2">Assessment Depth</label>
          <DepthSelector value={depth} onChange={setDepth} />
        </div>

        {/* Content */}
        <div>
          <label className="block text-sm font-medium mb-1">FSAR Section Text</label>
          <textarea
            value={content}
            onChange={e => setContent(e.target.value)}
            rows={8}
            placeholder="Paste your FSAR section text here..."
            className="w-full border rounded px-3 py-2 text-sm font-mono focus:outline-none focus:ring-1 focus:ring-green-400"
          />
        </div>

        {/* File upload */}
        <div>
          <label className="block text-sm font-medium mb-1">Or Upload a File</label>
          <FileUpload onFile={setFile} />
        </div>

        {error && <p className="text-sm text-red-600">{error}</p>}

        <button
          type="submit"
          disabled={isPending}
          className="w-full bg-green-600 text-white rounded py-2.5 font-medium hover:bg-green-700 disabled:opacity-50"
        >
          {isPending ? 'Submitting...' : 'Assess FSAR Strength →'}
        </button>
      </form>
    </div>
  )
}
