import { useMutation, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, FileSpreadsheet, Upload } from 'lucide-react'
import { type ChangeEvent, useState } from 'react'
import { Link } from 'react-router-dom'
import { Modal } from '../../components/ui/modal'
import { useToast } from '../../components/ui/toast'
import {
  confirmRepackingImportAlias,
  importRepackingWorkbook,
  previewRepackingWorkbook,
} from './api'
import type {
  CycleReviewChoices,
  RepackingImportPreview,
  RepackingImportSummary,
} from './types'

type ImportIssue = RepackingImportPreview['issues'][number]
type StandardChoice = {
  itemNumber: string
  itemName?: string
  workCenter: string
  standard: NonNullable<ImportIssue['otherCenterStandards']>[number]
}

const issueLabels: Record<string, string> = {
  MISSING_WORK_CENTER: 'Master Work Center belum ada atau belum aktif',
  MISSING_MASTER_CYCLETIME: 'Master CT Standard belum ada',
  CONFLICTING_CYCLETIME: 'Ada lebih dari satu CT Standard',
  MISSING_SCHEDULE_DATE: 'Tanggal ERP kosong atau tidak terbaca',
}

const cycleRejectionLabels: Record<string, string> = {
  UNKNOWN_WORK_CENTER: 'Belum terdaftar di master Work Center',
  INELIGIBLE_WORK_CENTER: 'Work center bukan Packing aktif dalam cakupan',
  CONFLICTING_CYCLE_TIME_ROWS:
    'Angka standar berbeda untuk item dan mesin yang sama',
}

export function RepackingImportPage() {
  const queryClient = useQueryClient()
  const toast = useToast()
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const [cycleReviewChoices, setCycleReviewChoices] =
    useState<CycleReviewChoices>({})
  const [replacementCenters, setReplacementCenters] = useState<
    Record<number, string>
  >({})
  const [summary, setSummary] = useState<RepackingImportSummary | null>(null)
  const [preview, setPreview] = useState<RepackingImportPreview | null>(null)
  const [standardChoice, setStandardChoice] = useState<StandardChoice | null>(
    null,
  )

  const previewMutation = useMutation({
    mutationFn: previewRepackingWorkbook,
    onSuccess: (result, input) => {
      setPreview(result)
      setCycleReviewChoices(input.cycleReviewChoices ?? {})
      setReplacementCenters({})
    },
    onError: (err) => {
      setErrorMessage(
        err instanceof Error ? err.message : 'Gagal membaca preview workbook.',
      )
    },
  })

  const aliasMutation = useMutation({
    mutationFn: confirmRepackingImportAlias,
    onSuccess: (result, input) => {
      setPreview(result)
      setStandardChoice(null)
      toast.success(
        input.sourceWorkCenter
          ? `Standar untuk ${input.workCenter} tersimpan`
          : 'Mapping standar tersimpan',
      )
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (err) => {
      setErrorMessage(
        err instanceof Error ? err.message : 'Gagal menyimpan pilihan standar.',
      )
    },
  })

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
    setPreview(null)
    setCycleReviewChoices({})
    setReplacementCenters({})
  }

  function handleUpload() {
    if (!selectedFile) return
    setErrorMessage(null)
    if (preview)
      importMutation.mutate({ file: selectedFile, cycleReviewChoices })
    else reviewCycles({})
  }

  function reviewCycles(choices: CycleReviewChoices) {
    if (!selectedFile) return
    setErrorMessage(null)
    previewMutation.mutate({ file: selectedFile, cycleReviewChoices: choices })
  }

  function assignCenter(row: number, relatedRows: number[] = []) {
    const center = replacementCenters[row]
    if (!center) return
    const workCenters = { ...cycleReviewChoices.workCenters }
    for (const target of [row, ...relatedRows]) workCenters[target] = center
    reviewCycles({ ...cycleReviewChoices, workCenters })
  }

  function closeStandardChoice() {
    if (aliasMutation.isPending) return
    setStandardChoice(null)
    setErrorMessage(null)
  }

  function saveStandardChoice() {
    if (!selectedFile || !standardChoice || aliasMutation.isPending) return
    setErrorMessage(null)
    aliasMutation.mutate({
      file: selectedFile,
      cycleReviewChoices,
      itemNumber: standardChoice.itemNumber,
      workCenter: standardChoice.workCenter,
      legacyName: standardChoice.standard.legacyName,
      sourceWorkCenter: standardChoice.standard.workCenter,
    })
  }

  const pending =
    previewMutation.isPending ||
    importMutation.isPending ||
    aliasMutation.isPending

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
            Maksimal 25 MB. Periksa preview sebelum menyimpan data.
          </p>
          <input
            id="repacking-file-input"
            type="file"
            accept=".xlsx,.xlsm"
            onChange={handleFileChange}
            disabled={pending}
            className="sr-only"
          />
        </label>

        {errorMessage && !standardChoice && (
          <div
            role="alert"
            className="rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs font-medium text-red-800"
          >
            {errorMessage}
          </div>
        )}

        {preview && (
          <section aria-label="Preview impor" className="space-y-4">
            <h2 className="text-sm font-semibold text-slate-900">
              Preview impor
            </h2>
            <dl className="grid grid-cols-2 gap-2 sm:grid-cols-4">
              {[
                ['Baris sumber raw_ax', preview.sourceRows],
                ['Kandidat Repacking', preview.candidateRows],
                ['Di luar cakupan', preview.outsideScopeRows],
                ['Siap dihitung', preview.readyRows],
                ['Kandidat WC 73 / 79', preview.optionalRows],
                ['Baris tanpa ID order', preview.invalidRows],
                ['Master Packing di file', preview.packingCenters],
                ['Master Proses dilewati', preview.ignoredCenters],
              ].map(([label, value]) => (
                <div
                  key={label}
                  className="rounded border border-slate-200 p-2"
                >
                  <dt className="text-xs text-slate-600">{label}</dt>
                  <dd className="text-lg font-semibold tabular-nums">
                    {value}
                  </dd>
                </div>
              ))}
            </dl>
            <p className="text-xs text-slate-600">
              CT Standard hanya diimpor untuk Work Center Packing aktif yang
              terdaftar di database. Sheet master_work_center dipakai untuk
              review. Kelola mesin di{' '}
              <Link to="/repacking/work-centers" className="underline">
                Master Work Center
              </Link>
              .
            </p>
            {!!(
              cycleReviewChoices.useRows?.length ||
              Object.keys(cycleReviewChoices.workCenters ?? {}).length
            ) &&
              !summary && (
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-slate-600">
                  <span>
                    Pilihan review akan disimpan saat konfirmasi impor.
                  </span>
                  <button
                    type="button"
                    disabled={pending}
                    className="underline"
                    onClick={() => reviewCycles({})}
                  >
                    Batalkan semua pilihan
                  </button>
                </div>
              )}
            {!!preview.rejectedCycleTimes?.length && (
              <section className="rounded-md border border-amber-200 bg-amber-50 p-3 text-xs text-amber-950">
                <h3 className="font-semibold">
                  {preview.rejectedCycleTimes.length} baris master_cycletime
                  dilewati
                </h3>
                <ul className="mt-2 max-h-80 divide-y divide-amber-200 overflow-auto">
                  {[...preview.rejectedCycleTimes]
                    .sort((a, b) => a.row - b.row)
                    .map((row) => (
                      <li key={row.row} className="space-y-1 py-2">
                        <p>
                          Baris {row.row} &middot; {row.itemNumber} &middot;{' '}
                          {row.workCenter || 'Work center kosong'}
                        </p>
                        <p>
                          {cycleRejectionLabels[row.reason] ?? row.reason}{' '}
                          &middot; {row.cycleTimeSec} detik &middot; MP {row.mp}{' '}
                          &middot; {row.beratPerKemasan} kg
                        </p>
                        {row.reason === 'CONFLICTING_CYCLE_TIME_ROWS' ? (
                          <button
                            type="button"
                            disabled={pending || !!summary}
                            className="rounded border bg-white px-2 py-1"
                            onClick={() =>
                              reviewCycles({
                                ...cycleReviewChoices,
                                useRows: [
                                  ...(cycleReviewChoices.useRows ?? []),
                                  row.row,
                                ],
                              })
                            }
                          >
                            Pakai baris {row.row}
                          </button>
                        ) : (
                          <div className="flex flex-wrap items-center gap-1.5">
                            <select
                              aria-label={'Work center baris ' + row.row}
                              disabled={pending || !!summary}
                              className="rounded border bg-white px-2 py-1"
                              value={replacementCenters[row.row] ?? ''}
                              onChange={(event) =>
                                setReplacementCenters({
                                  ...replacementCenters,
                                  [row.row]: event.target.value,
                                })
                              }
                            >
                              <option value="">Pilih work center aktif</option>
                              {preview.activeWorkCenters?.map((center) => (
                                <option key={center}>{center}</option>
                              ))}
                            </select>
                            <button
                              type="button"
                              disabled={
                                pending ||
                                !!summary ||
                                !replacementCenters[row.row]
                              }
                              className="rounded border bg-white px-2 py-1 disabled:opacity-50"
                              onClick={() => assignCenter(row.row)}
                            >
                              Terapkan
                            </button>
                            {!!row.workCenter &&
                              (preview.rejectedCycleTimes?.filter(
                                (other) =>
                                  other.workCenter === row.workCenter &&
                                  other.reason === row.reason,
                              ).length ?? 0) > 1 && (
                                <button
                                  type="button"
                                  disabled={
                                    pending ||
                                    !!summary ||
                                    !replacementCenters[row.row]
                                  }
                                  className="rounded border bg-white px-2 py-1 disabled:opacity-50"
                                  onClick={() =>
                                    assignCenter(
                                      row.row,
                                      preview.rejectedCycleTimes
                                        ?.filter(
                                          (other) =>
                                            other.workCenter ===
                                              row.workCenter &&
                                            other.reason === row.reason &&
                                            other.row !== row.row,
                                        )
                                        .map((other) => other.row),
                                    )
                                  }
                                >
                                  Terapkan ke semua kode {row.workCenter}
                                </button>
                              )}
                          </div>
                        )}
                      </li>
                    ))}
                </ul>
              </section>
            )}
            {preview.issues.length > 0 && (
              <div className="max-h-96 space-y-2 overflow-auto">
                {preview.issues.map((issue) => (
                  <div
                    key={JSON.stringify([
                      issue.code,
                      issue.workCenter,
                      issue.itemNumber,
                      issue.itemName,
                    ])}
                    className="rounded-md border border-amber-200 bg-amber-50 p-3 text-xs text-amber-950"
                  >
                    <p className="font-semibold">
                      {issue.workCenter} &middot;{' '}
                      {issueLabels[issue.code] ?? issue.code} &middot;{' '}
                      {issue.count} order
                    </p>
                    {issue.itemNumber && (
                      <p className="mt-1">
                        {issue.itemNumber} &middot; {issue.itemName}
                      </p>
                    )}
                    {!!issue.otherWorkCenters?.length && (
                      <p className="mt-1 font-medium">
                        Item ini punya standar di{' '}
                        {issue.otherWorkCenters.join(', ')}. Standar untuk{' '}
                        {issue.workCenter} belum tersedia.
                      </p>
                    )}
                    {!!issue.otherCenterStandards?.length && (
                      <div className="mt-3 rounded-md border border-slate-200 bg-white p-2.5 text-slate-800">
                        <p className="font-semibold">
                          Referensi standar mesin lain
                        </p>
                        <p className="mt-1 text-slate-600">
                          Cek angka untuk {issue.workCenter} sebelum menambahkan
                          standar mesin ini.
                        </p>
                        <ul className="mt-2 divide-y divide-slate-100">
                          {issue.otherCenterStandards.map((standard) => (
                            <li
                              key={
                                standard.workCenter + '/' + standard.legacyName
                              }
                              className="py-1.5"
                            >
                              <p className="font-medium">
                                {standard.workCenter} &middot;{' '}
                                {standard.legacyName}
                              </p>
                              <p className="text-slate-600">
                                {standard.score}% kemiripan &middot;{' '}
                                {standard.beratPerKemasan} kg per kemasan
                                &middot; {standard.cycleTimeSec} detik &middot;
                                MP {standard.mp}
                              </p>
                              <button
                                type="button"
                                className="mt-1.5 rounded border border-amber-300 px-2 py-1 font-medium hover:bg-amber-50 disabled:opacity-50"
                                disabled={pending || !!summary}
                                onClick={() => {
                                  if (!selectedFile || !issue.itemNumber) return
                                  setErrorMessage(null)
                                  setStandardChoice({
                                    itemNumber: issue.itemNumber,
                                    itemName: issue.itemName,
                                    workCenter: issue.workCenter,
                                    standard,
                                  })
                                }}
                              >
                                Pakai standar ini
                              </button>
                            </li>
                          ))}
                        </ul>
                      </div>
                    )}
                    <p className="mt-1">
                      Contoh di raw_ax:{' '}
                      {issue.examples
                        .map(
                          (example) =>
                            example.production + ' (baris ' + example.row + ')',
                        )
                        .join(', ')}
                    </p>
                    {issue.suggestions?.map((suggestion) => (
                      <div
                        key={suggestion.legacyName}
                        className="mt-2 flex flex-wrap items-center justify-between gap-2 rounded-md border border-amber-200 bg-white p-2"
                      >
                        <div>
                          <p className="font-medium">{suggestion.legacyName}</p>
                          <p className="mt-0.5 text-slate-600">
                            {suggestion.score}% kemiripan nama &middot;{' '}
                            {suggestion.beratPerKemasan} kg &middot;{' '}
                            {suggestion.cycleTimeSec} detik &middot; MP minimum{' '}
                            {suggestion.mp}
                          </p>
                        </div>
                        <button
                          type="button"
                          className="rounded border border-amber-300 px-2 py-1 font-medium hover:bg-amber-50 disabled:opacity-50"
                          disabled={pending || !!summary}
                          onClick={() => {
                            if (!selectedFile || !issue.itemNumber) return
                            setErrorMessage(null)
                            aliasMutation.mutate({
                              file: selectedFile,
                              cycleReviewChoices,
                              itemNumber: issue.itemNumber,
                              workCenter: issue.workCenter,
                              legacyName: suggestion.legacyName,
                            })
                          }}
                        >
                          Pakai standar ini
                        </button>
                      </div>
                    ))}
                  </div>
                ))}
              </div>
            )}
          </section>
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
                master_cycletime dilewati karena validasi:{' '}
                <strong>{summary.rejectedCycleTimes ?? 0}</strong>
              </li>
            </ul>
          </div>
        )}

        <div className="flex justify-end">
          <button
            type="button"
            disabled={!selectedFile || pending || !!summary}
            onClick={handleUpload}
            className="inline-flex cursor-pointer items-center gap-2 rounded-lg bg-slate-900 px-4 py-2 text-xs font-medium text-white transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-50"
          >
            <Upload className="h-3.5 w-3.5" />
            <span>
              {aliasMutation.isPending
                ? 'Menyimpan standar...'
                : pending
                  ? preview
                    ? 'Mengimpor...'
                    : 'Membaca workbook...'
                  : preview
                    ? 'Konfirmasi impor'
                    : 'Preview workbook'}
            </span>
          </button>
        </div>
      </div>
      <Modal
        open={!!standardChoice}
        title="Pakai standar mesin lain"
        onClose={closeStandardChoice}
      >
        {standardChoice && (
          <div className="space-y-4 pt-4 text-sm text-slate-700">
            <p>
              Salin standar dari{' '}
              <strong>{standardChoice.standard.workCenter}</strong> ke{' '}
              <strong>{standardChoice.workCenter}</strong> untuk{' '}
              <strong>{standardChoice.itemNumber}</strong>{' '}
              {standardChoice.itemName}.
            </p>
            <dl className="grid grid-cols-3 gap-2 rounded-lg bg-slate-50 p-3 text-xs">
              <div>
                <dt>CT Standard (s)</dt>
                <dd className="font-semibold">
                  {standardChoice.standard.cycleTimeSec}
                </dd>
              </div>
              <div>
                <dt>MP minimum</dt>
                <dd className="font-semibold">{standardChoice.standard.mp}</dd>
              </div>
              <div>
                <dt>Berat/Kms (Kg)</dt>
                <dd className="font-semibold">
                  {standardChoice.standard.beratPerKemasan}
                </dd>
              </div>
            </dl>
            {errorMessage && (
              <p role="alert" className="text-xs text-red-800">
                {errorMessage}
              </p>
            )}
            <div className="flex justify-end gap-2">
              <button
                type="button"
                onClick={closeStandardChoice}
                disabled={aliasMutation.isPending}
                className="rounded-lg border border-slate-200 px-3 py-2 text-xs font-medium disabled:opacity-50"
              >
                Batal
              </button>
              <button
                type="button"
                onClick={saveStandardChoice}
                disabled={aliasMutation.isPending}
                className="rounded-lg bg-slate-900 px-3 py-2 text-xs font-medium text-white disabled:opacity-50"
              >
                {aliasMutation.isPending ? 'Menyimpan…' : 'Simpan standar'}
              </button>
            </div>
          </div>
        )}
      </Modal>
    </div>
  )
}
