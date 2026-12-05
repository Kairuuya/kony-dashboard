import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useToast } from '../../components/ui/toast'
import { trackUxEvent } from '../../lib/telemetry'
import { uploadWorkbook } from './api'
import { ImportDropzone } from './components/import-dropzone'

export function ImportPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const toast = useToast()
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [uploadPercent, setUploadPercent] = useState<number>(0)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)

  const uploadMutation = useMutation({
    mutationFn: (file: File) =>
      uploadWorkbook(file, (pct) => setUploadPercent(pct)),
    onSuccess: (batch) => {
      trackUxEvent('import.upload_completed', { batchId: batch.id })
      toast.success(
        'Workbook uploaded',
        `${batch.originalFilename} queued for validation.`,
      )
      void queryClient.invalidateQueries({ queryKey: ['imports'] })
      navigate(`/imports/${batch.id}`)
    },
    onError: (err) => {
      setUploadPercent(0)
      setErrorMessage(
        err instanceof Error ? err.message : 'Failed to upload workbook.',
      )
    },
  })

  function handleUpload() {
    if (!selectedFile) {
      return
    }
    setErrorMessage(null)
    setUploadPercent(0)
    trackUxEvent('import.upload_started', { sizeBytes: selectedFile.size })
    uploadMutation.mutate(selectedFile)
  }

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">
            Import New Full Export
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Upload a full AX `.xlsx` export. Rows are validated and staged for
            preview before updating the active production snapshot.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Link
            to="/repacking/import"
            className="rounded-lg border border-blue-200 bg-blue-50 px-3 py-1.5 text-xs font-medium text-blue-700 transition hover:bg-blue-100"
          >
            Import Repacking (.xlsx / .xlsm)
          </Link>
          <Link
            to="/imports"
            className="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50"
          >
            Import History
          </Link>
        </div>
      </div>

      <div className="rounded-lg border border-slate-200 bg-white p-6">
        <ImportDropzone
          selectedFile={selectedFile}
          onSelectFile={setSelectedFile}
          disabled={uploadMutation.isPending}
        />

        {uploadMutation.isPending && (
          <div className="mt-4 space-y-1.5">
            <div className="flex items-center justify-between text-[11px] font-medium text-slate-600">
              <span>Uploading workbook...</span>
              <span className="tabular-nums">{uploadPercent}%</span>
            </div>
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
              <div
                className="h-full rounded-full bg-blue-600 transition-all duration-150"
                style={{ width: `${uploadPercent}%` }}
              />
            </div>
          </div>
        )}

        {errorMessage && (
          <div
            role="alert"
            className="mt-4 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-800"
          >
            {errorMessage}
          </div>
        )}

        <div className="mt-5 flex items-center justify-end gap-3">
          <button
            type="button"
            disabled={!selectedFile || uploadMutation.isPending}
            onClick={handleUpload}
            className="rounded-md bg-slate-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {uploadMutation.isPending
              ? 'Uploading & Queuing...'
              : 'Upload & Validate'}
          </button>
        </div>
      </div>
    </div>
  )
}
