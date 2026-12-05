import { FileSpreadsheet, Upload } from 'lucide-react'
import { type ChangeEvent, type DragEvent, useRef, useState } from 'react'

interface ImportDropzoneProps {
  onSelectFile: (file: File) => void
  selectedFile: File | null
  disabled?: boolean
}

export function ImportDropzone({
  onSelectFile,
  selectedFile,
  disabled,
}: ImportDropzoneProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [dragging, setDragging] = useState(false)
  const [clientError, setClientError] = useState<string | null>(null)

  function validateAndEmit(file: File | undefined) {
    setClientError(null)
    if (!file) {
      return
    }
    const lower = file.name.toLowerCase()
    if (!lower.endsWith('.xlsx') && !lower.endsWith('.xlsm')) {
      setClientError('Only .xlsx or .xlsm Excel workbooks are accepted.')
      return
    }
    if (file.size > 25 * 1024 * 1024) {
      setClientError('Workbook exceeds the 25 MiB upload limit.')
      return
    }
    onSelectFile(file)
  }

  function handleChange(event: ChangeEvent<HTMLInputElement>) {
    validateAndEmit(event.target.files?.[0])
  }

  function handleDrop(event: DragEvent<HTMLDivElement>) {
    event.preventDefault()
    setDragging(false)
    if (disabled) {
      return
    }
    validateAndEmit(event.dataTransfer.files[0])
  }

  return (
    <div>
      <section
        aria-label="Excel workbook dropzone"
        onDragOver={(e) => {
          e.preventDefault()
          setDragging(true)
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={handleDrop}
        className={[
          'flex flex-col items-center justify-center rounded-lg border-2 border-dashed p-8 text-center transition',
          dragging
            ? 'border-slate-900 bg-slate-100'
            : 'border-slate-300 bg-slate-50',
        ].join(' ')}
      >
        <Upload className="h-7 w-7 text-slate-500" />
        <p className="mt-3 text-sm font-medium text-slate-900">
          Drop full AX `.xlsx` or `.xlsm` export here, or browse
        </p>
        <p className="mt-1 text-xs text-slate-500">
          Expected worksheet: raw_ax or Sheet1 with required AX columns (max 25
          MiB).
        </p>

        <input
          ref={inputRef}
          type="file"
          accept=".xlsx,.xlsm"
          aria-label="Select XLSX or XLSM workbook"
          onChange={handleChange}
          disabled={disabled}
          className="sr-only"
        />
        <button
          type="button"
          disabled={disabled}
          onClick={() => inputRef.current?.click()}
          className="mt-4 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-800 hover:bg-slate-100 disabled:opacity-50"
        >
          Choose .xlsx / .xlsm file
        </button>

        {selectedFile && (
          <div className="mt-4 flex items-center gap-2 rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-800">
            <FileSpreadsheet className="h-4 w-4 text-emerald-700" />
            <span className="font-medium">{selectedFile.name}</span>
            <span className="tabular-nums text-slate-500">
              ({(selectedFile.size / 1024).toFixed(1)} KiB)
            </span>
          </div>
        )}
      </section>

      {clientError && (
        <p role="alert" className="mt-2 text-xs text-red-700">
          {clientError}
        </p>
      )}
    </div>
  )
}
