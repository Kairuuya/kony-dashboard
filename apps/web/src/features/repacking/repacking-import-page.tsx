import { useMutation, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, FileSpreadsheet, Upload } from 'lucide-react'
import { type ChangeEvent, useState } from 'react'
import { Link } from 'react-router-dom'
import { useToast } from '../../components/ui/toast'
import { importRepackingWorkbook } from './api'
import type { RepackingImportSummary } from './types'

export function RepackingImportPage() {
  const queryClient = useQueryClient()
  const toast = useToast()
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const [summary, setSummary] = useState<RepackingImportSummary | null>(null)

  const importMutation = useMutation({
    mutationFn: importRepackingWorkbook,
    onSuccess: (res) => {
      setSummary(res)
      toast.success(
        'Import Repacking berhasil',
        `${res.rawAxCount} baris raw_ax diproses.`,
      )
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (err) => {
      setErrorMessage(
        err instanceof Error ? err.message : 'Gagal mengimport file repacking.',
      )
    },
  })

  function handleFileChange(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0] ?? null
    setSelectedFile(file)
    setErrorMessage(null)
    setSummary(null)
  }

  function handleUpload() {
    if (!selectedFile) return
    setErrorMessage(null)
    importMutation.mutate(selectedFile)
  }

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">
            Import Repacking Workbook
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Mendukung format <code>.xlsx</code> dan <code>.xlsm</code> untuk
            sheet <code>raw_ax</code>, <code>master_employee</code>,{' '}
            <code>master_cycletime</code>, dan <code>master_work_center</code>.
          </p>
        </div>
        <Link
          to="/repacking/orders"
          className="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
        >
          Ke Repacking Orders
        </Link>
      </div>

      <div className="rounded-xl border border-slate-200 bg-white p-6 space-y-4">
        <label
          htmlFor="repacking-file-input"
          className="flex cursor-pointer flex-col items-center justify-center rounded-lg border-2 border-dashed border-slate-300 bg-slate-50/60 px-6 py-10 text-center transition hover:border-slate-400 hover:bg-slate-50"
        >
          <FileSpreadsheet className="h-8 w-8 text-slate-400" />
          <p className="mt-2 text-sm font-medium text-slate-800">
            {selectedFile ? selectedFile.name : 'Pilih file .xlsx atau .xlsm'}
          </p>
          <p className="mt-1 text-xs text-slate-500">
            Maksimal 25 MB. Data master yang kosong di file wajib dilengkapi di
            web (tanpa fallback).
          </p>
          <input
            id="repacking-file-input"
            type="file"
            accept=".xlsx,.xlsm"
            onChange={handleFileChange}
            className="sr-only"
          />
        </label>

        {errorMessage && (
          <div
            role="alert"
            className="rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs font-medium text-red-800"
          >
            {errorMessage}
          </div>
        )}

        {summary && (
          <div className="rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-xs text-emerald-900">
            <div className="flex items-center gap-2 font-semibold">
              <CheckCircle2 className="h-4 w-4 text-emerald-600" />
              <span>Import selesai</span>
            </div>
            <ul className="mt-2 grid grid-cols-2 gap-1.5 sm:grid-cols-4">
              <li>
                raw_ax: <strong>{summary.rawAxCount}</strong>
              </li>
              <li>
                master_employee: <strong>{summary.employeesCount}</strong>
              </li>
              <li>
                master_cycletime: <strong>{summary.cycleTimesCount}</strong>
              </li>
              <li>
                master_work_center: <strong>{summary.workCentersCount}</strong>
              </li>
            </ul>
          </div>
        )}

        <div className="flex justify-end">
          <button
            type="button"
            disabled={!selectedFile || importMutation.isPending}
            onClick={handleUpload}
            className="inline-flex cursor-pointer items-center gap-2 rounded-lg bg-slate-900 px-4 py-2 text-xs font-medium text-white transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-50"
          >
            <Upload className="h-3.5 w-3.5" />
            <span>
              {importMutation.isPending
                ? 'Mengimport...'
                : 'Upload & Proses Workbook'}
            </span>
          </button>
        </div>
      </div>
    </div>
  )
}
