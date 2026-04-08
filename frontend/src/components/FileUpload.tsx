import { useRef, useState, type DragEvent, type ChangeEvent } from 'react'
import { cn } from '@/lib/utils'

interface Props {
  onFile: (file: File) => void
  accept?: string
  label?: string
}

export function FileUpload({ onFile, accept = '.txt,.pdf,.docx', label = 'Drop a file or click to upload' }: Props) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [dragOver, setDragOver] = useState(false)
  const [fileName, setFileName] = useState<string | null>(null)

  const handleDrop = (e: DragEvent) => {
    e.preventDefault()
    setDragOver(false)
    const file = e.dataTransfer.files[0]
    if (file) {
      setFileName(file.name)
      onFile(file)
    }
  }

  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (file) {
      setFileName(file.name)
      onFile(file)
    }
  }

  return (
    <div
      className={cn(
        'border-2 border-dashed rounded-lg p-6 text-center cursor-pointer transition-colors',
        dragOver ? 'border-blue-500 bg-blue-50' : 'border-gray-300 hover:border-gray-400',
      )}
      onDragOver={(e) => { e.preventDefault(); setDragOver(true) }}
      onDragLeave={() => setDragOver(false)}
      onDrop={handleDrop}
      onClick={() => inputRef.current?.click()}
    >
      <input ref={inputRef} type="file" accept={accept} className="hidden" onChange={handleChange} />
      {fileName ? (
        <p className="text-sm text-gray-700 font-medium">{fileName}</p>
      ) : (
        <>
          <p className="text-sm text-gray-500">{label}</p>
          <p className="text-xs text-gray-400 mt-1">Supports: {accept}</p>
        </>
      )}
    </div>
  )
}
