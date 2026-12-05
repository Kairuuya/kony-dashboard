import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { AlertTriangle, Edit3, Plus } from 'lucide-react'
import { type FormEvent, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { Modal } from '../../components/ui/modal'
import { ErrorBanner } from '../../components/ui/query-states'
import { useToast } from '../../components/ui/toast'
import {
  createRepackingOrder,
  fetchEmployees,
  fetchRepackingOrders,
  updateRepackingOrder,
} from './api'
import { computeRepackingPreview, type RepackingOrderView } from './types'

interface EditorState {
  mode: 'create' | 'edit'
  rawAxId?: number
  entryId?: string
  production: string
  itemNumber: string
  itemName: string
  workCenter: string
  quantity: number
  employeeId: string
  employeeIds: string[]
  cycleTimeSec: string
  manPower: string
  actualEmployeeCount: string
  workHoursPerPerson: string
  beratPerKemasan: string
  aktualQtyKemasan: string
  lossKemasan: string
}

export function RepackingOrdersPage() {
  const queryClient = useQueryClient()
  const toast = useToast()
  const [search, setSearch] = useState('')
  const [empSearch, setEmpSearch] = useState('')
  const [editor, setEditor] = useState<EditorState | null>(null)
  const [formError, setFormError] = useState<string | null>(null)

  const ordersQuery = useQuery({
    queryKey: ['repacking', 'orders'],
    queryFn: fetchRepackingOrders,
  })
  const employeesQuery = useQuery({
    queryKey: ['repacking', 'masters', 'employees'],
    queryFn: fetchEmployees,
  })

  const createMutation = useMutation({
    mutationFn: createRepackingOrder,
    onSuccess: () => {
      toast.success('Data repacking disimpan')
      setEditor(null)
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (err) => {
      setFormError(
        err instanceof Error ? err.message : 'Gagal menyimpan data repacking.',
      )
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({
      id,
      payload,
    }: {
      id: string
      payload: Parameters<typeof updateRepackingOrder>[1]
    }) => updateRepackingOrder(id, payload),
    onSuccess: () => {
      toast.success('Data repacking diperbarui')
      setEditor(null)
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (err) => {
      setFormError(
        err instanceof Error
          ? err.message
          : 'Gagal memperbarui data repacking.',
      )
    },
  })

  const filteredOrders = useMemo(() => {
    const q = search.trim().toLowerCase()
    const list = ordersQuery.data ?? []
    if (!q) return list
    return list.filter(
      (item) =>
        item.production.toLowerCase().includes(q) ||
        item.itemNumber.toLowerCase().includes(q) ||
        item.itemName.toLowerCase().includes(q) ||
        item.workCenter.toLowerCase().includes(q) ||
        item.employeeName.toLowerCase().includes(q),
    )
  }, [ordersQuery.data, search])

  const filteredEmployees = useMemo(() => {
    const q = empSearch.trim().toLowerCase()
    const list = employeesQuery.data ?? []
    if (!q) return list.slice(0, 8)
    return list
      .filter(
        (emp) =>
          emp.id.toLowerCase().includes(q) ||
          emp.name.toLowerCase().includes(q) ||
          emp.position.toLowerCase().includes(q),
      )
      .slice(0, 8)
  }, [employeesQuery.data, empSearch])

  const livePreview = useMemo(() => {
    if (!editor) return null
    const qty = Number(editor.quantity) || 0
    const ct = Number(editor.cycleTimeSec) || 0
    const mp = Number(editor.manPower) || 0
    const empCount = Number(editor.actualEmployeeCount) || mp
    const wh = Number(editor.workHoursPerPerson) || 8
    const berat = Number(editor.beratPerKemasan) || 0
    const aktual = Number(editor.aktualQtyKemasan) || 0
    const lossKms = Number(editor.lossKemasan) || 0
    return computeRepackingPreview({
      quantity: qty,
      cycleTimeSec: ct,
      manPower: mp,
      actualEmployeeCount: empCount,
      workHoursPerPerson: wh,
      beratPerKemasan: berat,
      aktualQtyKemasan: aktual,
      lossKemasan: lossKms,
    })
  }, [editor])

  function openNewModal() {
    setFormError(null)
    setEmpSearch('')
    const firstEmp = employeesQuery.data?.[0]?.id ?? ''
    setEditor({
      mode: 'create',
      production: '',
      itemNumber: '',
      itemName: '',
      workCenter: '',
      quantity: 0,
      employeeId: firstEmp,
      employeeIds: firstEmp ? [firstEmp] : [],
      cycleTimeSec: '',
      manPower: '',
      actualEmployeeCount: firstEmp ? '1' : '',
      workHoursPerPerson: '8',
      beratPerKemasan: '',
      aktualQtyKemasan: '',
      lossKemasan: '0',
    })
  }

  function openRowEditor(row: RepackingOrderView) {
    setFormError(null)
    setEmpSearch('')
    const fallbackEmp = row.employeeId || (employeesQuery.data?.[0]?.id ?? '')
    const initialIds =
      row.employeeIds && row.employeeIds.length > 0
        ? row.employeeIds
        : fallbackEmp
          ? [fallbackEmp]
          : []
    const initialCount =
      row.actualEmployeeCount > 0
        ? row.actualEmployeeCount
        : initialIds.length > 0
          ? initialIds.length
          : row.manPower > 0
            ? row.manPower
            : 1
    setEditor({
      mode: row.entryId ? 'edit' : 'create',
      rawAxId: row.rawAxId,
      entryId: row.entryId,
      production: row.production,
      itemNumber: row.itemNumber,
      itemName: row.itemName,
      workCenter: row.workCenter,
      quantity: row.quantity,
      employeeId: fallbackEmp,
      employeeIds: initialIds,
      cycleTimeSec: row.cycleTimeSec > 0 ? String(row.cycleTimeSec) : '',
      manPower: row.manPower > 0 ? String(row.manPower) : '',
      actualEmployeeCount: String(initialCount),
      workHoursPerPerson: String(
        row.workHoursPerPerson > 0 ? row.workHoursPerPerson : 8,
      ),
      beratPerKemasan:
        row.beratPerKemasan > 0 ? String(row.beratPerKemasan) : '',
      aktualQtyKemasan:
        row.aktualQtyKemasan !== undefined ? String(row.aktualQtyKemasan) : '',
      lossKemasan: String(row.lossKemasan ?? 0),
    })
  }

  function toggleEmployeeSelection(empId: string) {
    if (!editor) return
    const exists = editor.employeeIds.includes(empId)
    const nextIds = exists
      ? editor.employeeIds.filter((id) => id !== empId)
      : [...editor.employeeIds, empId]
    setEditor({
      ...editor,
      employeeIds: nextIds,
      employeeId: nextIds[0] ?? '',
      actualEmployeeCount: String(
        nextIds.length > 0
          ? nextIds.length
          : Number(editor.actualEmployeeCount) || 1,
      ),
    })
  }

  function handleSave(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!editor) return
    setFormError(null)

    const mp = Number(editor.manPower)
    const empCount = Number(editor.actualEmployeeCount)
    const ct = Number(editor.cycleTimeSec)
    const wh = Number(editor.workHoursPerPerson)
    const berat = Number(editor.beratPerKemasan)
    const aktual = Number(editor.aktualQtyKemasan)
    const lossKms = Number(editor.lossKemasan)

    if (!editor.employeeId) {
      setFormError('Minimal 1 Employee wajib dipilih.')
      return
    }
    if (!Number.isFinite(mp) || mp <= 0) {
      setFormError('Man Power (MP) wajib diisi (> 0).')
      return
    }
    if (!Number.isFinite(empCount) || empCount <= 0) {
      setFormError('Jumlah Employee wajib diisi (> 0).')
      return
    }
    if (!Number.isFinite(wh) || wh <= 0) {
      setFormError('Jam kerja per orang wajib > 0.')
      return
    }
    if (
      editor.aktualQtyKemasan.trim() === '' ||
      !Number.isFinite(aktual) ||
      aktual < 0
    ) {
      setFormError('Aktual Qty Kemasan wajib diisi (>= 0).')
      return
    }
    if (!Number.isFinite(lossKms) || lossKms < 0) {
      setFormError('Loss Kemasan harus >= 0.')
      return
    }

    if (editor.mode === 'edit' && editor.entryId) {
      updateMutation.mutate({
        id: editor.entryId,
        payload: {
          employeeId: editor.employeeId,
          employeeIds: editor.employeeIds,
          manPower: mp,
          actualEmployeeCount: empCount,
          workHoursPerPerson: wh,
          cycleTimeSec: Number.isFinite(ct) && ct > 0 ? ct : undefined,
          beratPerKemasan:
            Number.isFinite(berat) && berat > 0 ? berat : undefined,
          aktualQtyKemasan: aktual,
          lossKemasan: lossKms,
        },
      })
      return
    }

    createMutation.mutate({
      rawAxId: editor.rawAxId,
      production: editor.production.trim(),
      itemNumber: editor.itemNumber.trim(),
      itemName: editor.itemName.trim(),
      workCenter: editor.workCenter.trim(),
      quantity: Number(editor.quantity) || 0,
      employeeId: editor.employeeId,
      employeeIds: editor.employeeIds,
      manPower: mp,
      actualEmployeeCount: empCount,
      workHoursPerPerson: wh,
      cycleTimeSec: Number.isFinite(ct) && ct > 0 ? ct : undefined,
      beratPerKemasan: Number.isFinite(berat) && berat > 0 ? berat : undefined,
      aktualQtyKemasan: aktual,
      lossKemasan: lossKms,
    })
  }

  const isSaving = createMutation.isPending || updateMutation.isPending

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">
            Repacking Orders &amp; List
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Gabungan data <code>raw_ax</code>, <code>master_cycletime</code>,
            dan input aktual repacking (dapat ditambah &amp; diedit langsung di
            web).
          </p>
        </div>
        <div className="flex items-center gap-2">
          <input
            type="search"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Cari production, item, work center..."
            className="w-56 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900 placeholder:text-slate-400 focus:border-slate-900 focus:outline-none"
          />
          <button
            type="button"
            onClick={openNewModal}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-slate-800"
          >
            <Plus className="h-3.5 w-3.5" />
            Tambah Data
          </button>
        </div>
      </div>

      {ordersQuery.error && (
        <ErrorBanner
          message={
            ordersQuery.error instanceof Error
              ? ordersQuery.error.message
              : 'Gagal memuat repacking orders.'
          }
          onRetry={() => void ordersQuery.refetch()}
        />
      )}

      <div className="rounded-xl border border-slate-200 bg-white overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-200 bg-slate-50 text-[11px] uppercase tracking-wider text-slate-500">
              <tr>
                <th className="px-3 py-2.5">Production</th>
                <th className="px-3 py-2.5">Item</th>
                <th className="px-3 py-2.5">Work Center</th>
                <th className="px-3 py-2.5 text-right">Qty</th>
                <th className="px-3 py-2.5 text-right">CT (s)</th>
                <th className="px-3 py-2.5 text-right">MP</th>
                <th className="px-3 py-2.5 text-right">Jml Emp</th>
                <th className="px-3 py-2.5 text-right">Loading (h)</th>
                <th className="px-3 py-2.5 text-right">Working (h)</th>
                <th className="px-3 py-2.5 text-right">WHE (%)</th>
                <th className="px-3 py-2.5">Employee</th>
                <th className="px-3 py-2.5 text-right">Berat/Kms</th>
                <th className="px-3 py-2.5 text-right">Aktual Qty</th>
                <th className="px-3 py-2.5 text-right">Plan (Kg)</th>
                <th className="px-3 py-2.5 text-right">Aktual (Kg)</th>
                <th className="px-3 py-2.5 text-right">Loss Kms</th>
                <th className="px-3 py-2.5 text-right">Loss Pack</th>
                <th className="px-3 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {filteredOrders.length > 0 ? (
                filteredOrders.map((row) => {
                  const hasMissing =
                    row.missingMasters && row.missingMasters.length > 0
                  return (
                    <tr
                      key={`${row.rawAxId ?? 'm'}-${row.entryId ?? row.production}`}
                      className="hover:bg-slate-50/70"
                    >
                      <td className="px-3 py-2.5 font-mono font-medium text-slate-900">
                        {row.production}
                      </td>
                      <td className="px-3 py-2.5">
                        <div className="font-medium text-slate-900">
                          {row.itemNumber}
                        </div>
                        <div className="max-w-[160px] truncate text-[11px] text-slate-500">
                          {row.itemName}
                        </div>
                      </td>
                      <td className="px-3 py-2.5 font-medium text-slate-700">
                        {row.workCenter}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.quantity}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.cycleTimeSec > 0 ? row.cycleTimeSec : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.manPower > 0 ? row.manPower : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.metrics
                          ? row.metrics.loadingHours.toFixed(2)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.metrics
                          ? row.metrics.workingHours.toFixed(2)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right font-semibold tabular-nums">
                        {row.metrics
                          ? `${row.metrics.whePercent.toFixed(1)}%`
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5">
                        {row.employeeName ? (
                          <div>
                            <div className="font-medium text-slate-900">
                              {row.employeeName}
                            </div>
                            <div className="font-mono text-[10px] text-slate-500">
                              {row.employeeId}
                            </div>
                          </div>
                        ) : (
                          <span className="text-slate-400">Belum diisi</span>
                        )}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.beratPerKemasan > 0 ? row.beratPerKemasan : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.aktualQtyKemasan !== undefined
                          ? row.aktualQtyKemasan
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.metrics
                          ? row.metrics.planningKemasanKg.toFixed(1)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.metrics
                          ? row.metrics.aktualBeratKg.toFixed(1)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right">
                        {hasMissing ? (
                          <div className="inline-flex items-center gap-1.5">
                            <span
                              title={row.missingMasters.join(', ')}
                              className="inline-flex items-center gap-1 rounded bg-amber-100 px-2 py-0.5 text-[10px] font-medium text-amber-800"
                            >
                              <AlertTriangle className="h-3 w-3" />
                              Master Kosong
                            </span>
                            <Link
                              to={
                                row.missingMasters.includes(
                                  'MISSING_WORK_CENTER',
                                )
                                  ? '/repacking/work-centers'
                                  : '/repacking/cycle-times'
                              }
                              className="rounded border border-amber-300 bg-white px-2 py-0.5 text-[11px] font-medium text-amber-900 hover:bg-amber-50"
                            >
                              Lengkapi
                            </Link>
                          </div>
                        ) : (
                          <button
                            type="button"
                            onClick={() => openRowEditor(row)}
                            className="inline-flex cursor-pointer items-center gap-1 rounded border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                          >
                            <Edit3 className="h-3 w-3" />
                            {row.entryId ? 'Edit' : 'Input'}
                          </button>
                        )}
                      </td>
                    </tr>
                  )
                })
              ) : (
                <tr>
                  <td
                    colSpan={15}
                    className="px-4 py-10 text-center text-slate-500"
                  >
                    Belum ada data repacking. Import workbook atau klik
                    &ldquo;Tambah Data&rdquo;.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      <Modal
        open={editor !== null}
        onClose={() => setEditor(null)}
        title={
          editor?.mode === 'edit'
            ? 'Edit Data Repacking'
            : 'Tambah Data Repacking'
        }
      >
        {editor && (
          <form onSubmit={handleSave} className="space-y-4">
            {formError && (
              <div
                role="alert"
                className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-800"
              >
                {formError}
              </div>
            )}

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label
                  htmlFor="rp-production"
                  className="block text-xs font-medium text-slate-700"
                >
                  Production Order
                </label>
                <input
                  id="rp-production"
                  type="text"
                  disabled={
                    editor.rawAxId !== undefined || editor.mode === 'edit'
                  }
                  value={editor.production}
                  onChange={(e) =>
                    setEditor({ ...editor, production: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
              <div>
                <label
                  htmlFor="rp-wc"
                  className="block text-xs font-medium text-slate-700"
                >
                  Work Center
                </label>
                <input
                  id="rp-wc"
                  type="text"
                  disabled={
                    editor.rawAxId !== undefined || editor.mode === 'edit'
                  }
                  value={editor.workCenter}
                  onChange={(e) =>
                    setEditor({ ...editor, workCenter: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
              <div>
                <label
                  htmlFor="rp-item"
                  className="block text-xs font-medium text-slate-700"
                >
                  Item Number
                </label>
                <input
                  id="rp-item"
                  type="text"
                  disabled={
                    editor.rawAxId !== undefined || editor.mode === 'edit'
                  }
                  value={editor.itemNumber}
                  onChange={(e) =>
                    setEditor({ ...editor, itemNumber: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
              <div>
                <label
                  htmlFor="rp-qty"
                  className="block text-xs font-medium text-slate-700"
                >
                  Quantity
                </label>
                <input
                  id="rp-qty"
                  type="number"
                  step="any"
                  disabled={
                    editor.rawAxId !== undefined || editor.mode === 'edit'
                  }
                  value={editor.quantity}
                  onChange={(e) =>
                    setEditor({ ...editor, quantity: Number(e.target.value) })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
            </div>

            <div className="space-y-2">
              <label
                htmlFor="rp-emp-search"
                className="block text-xs font-medium text-slate-700"
              >
                Pilih Employee (Ketik nama / ID untuk search)
              </label>
              <input
                id="rp-emp-search"
                type="search"
                value={empSearch}
                onChange={(e) => setEmpSearch(e.target.value)}
                placeholder="Cari employee ID, nama, atau posisi..."
                className="block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
              />
              {editor.employeeIds.length > 0 && (
                <div className="flex flex-wrap gap-1.5">
                  {editor.employeeIds.map((id) => {
                    const found = employeesQuery.data?.find((e) => e.id === id)
                    return (
                      <button
                        key={id}
                        type="button"
                        onClick={() => toggleEmployeeSelection(id)}
                        className="inline-flex cursor-pointer items-center gap-1 rounded-full bg-slate-900 px-2.5 py-0.5 text-[11px] font-medium text-white hover:bg-slate-700"
                      >
                        <span>{found ? `${found.name} (${id})` : id}</span>
                        <span aria-hidden="true">×</span>
                      </button>
                    )
                  })}
                </div>
              )}
              <div className="max-h-28 overflow-y-auto rounded-md border border-slate-200 bg-slate-50/70 divide-y divide-slate-100">
                {filteredEmployees.map((emp) => {
                  const selected = editor.employeeIds.includes(emp.id)
                  return (
                    <button
                      key={emp.id}
                      type="button"
                      onClick={() => toggleEmployeeSelection(emp.id)}
                      className={`flex w-full cursor-pointer items-center justify-between px-3 py-1.5 text-left text-xs transition ${
                        selected
                          ? 'bg-blue-50 font-medium text-blue-900'
                          : 'hover:bg-white text-slate-700'
                      }`}
                    >
                      <span>
                        <span className="font-mono text-[11px]">{emp.id}</span>{' '}
                        — {emp.name}
                      </span>
                      <span className="text-[11px] text-slate-500">
                        {selected ? 'Dipilih' : emp.position || 'Operator'}
                      </span>
                    </button>
                  )
                })}
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
              <div>
                <label
                  htmlFor="rp-mp"
                  className="block text-xs font-medium text-slate-700"
                >
                  Man Power Standar (MP) *
                </label>
                <input
                  id="rp-mp"
                  type="number"
                  step="any"
                  min="0.1"
                  required
                  value={editor.manPower}
                  onChange={(e) =>
                    setEditor({ ...editor, manPower: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
              <div>
                <label
                  htmlFor="rp-emp-count"
                  className="block text-xs font-medium text-slate-700"
                >
                  Jumlah Employee *
                </label>
                <input
                  id="rp-emp-count"
                  type="number"
                  step="any"
                  min="0.1"
                  required
                  value={editor.actualEmployeeCount}
                  onChange={(e) =>
                    setEditor({
                      ...editor,
                      actualEmployeeCount: e.target.value,
                    })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
              <div>
                <label
                  htmlFor="rp-wh"
                  className="block text-xs font-medium text-slate-700"
                >
                  Jam Kerja / Orang
                </label>
                <input
                  id="rp-wh"
                  type="number"
                  step="any"
                  min="0.1"
                  required
                  value={editor.workHoursPerPerson}
                  onChange={(e) =>
                    setEditor({ ...editor, workHoursPerPerson: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
              <div>
                <label
                  htmlFor="rp-ct"
                  className="block text-xs font-medium text-slate-700"
                >
                  Cycle Time (detik)
                </label>
                <input
                  id="rp-ct"
                  type="number"
                  step="any"
                  min="0.1"
                  value={editor.cycleTimeSec}
                  onChange={(e) =>
                    setEditor({ ...editor, cycleTimeSec: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
              <div>
                <label
                  htmlFor="rp-aktual"
                  className="block text-xs font-medium text-slate-700"
                >
                  Aktual Qty Kemasan *
                </label>
                <input
                  id="rp-aktual"
                  type="number"
                  step="any"
                  min="0"
                  required
                  value={editor.aktualQtyKemasan}
                  onChange={(e) =>
                    setEditor({ ...editor, aktualQtyKemasan: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
              <div>
                <label
                  htmlFor="rp-loss"
                  className="block text-xs font-medium text-slate-700"
                >
                  Loss Kemasan
                </label>
                <input
                  id="rp-loss"
                  type="number"
                  step="any"
                  min="0"
                  value={editor.lossKemasan}
                  onChange={(e) =>
                    setEditor({ ...editor, lossKemasan: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
            </div>

            {livePreview && (
              <div className="rounded-lg border border-slate-200 bg-slate-50 p-3 text-xs">
                <p className="font-semibold text-slate-700">Live Kalkulasi</p>
                <div className="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-6">
                  <div>
                    <span className="text-[10px] text-slate-500">
                      Loading (h)
                    </span>
                    <p className="font-mono font-semibold text-slate-900">
                      {livePreview.loadingHours.toFixed(2)}
                    </p>
                  </div>
                  <div>
                    <span className="text-[10px] text-slate-500">
                      Working (h)
                    </span>
                    <p className="font-mono font-semibold text-slate-900">
                      {livePreview.workingHours.toFixed(2)}
                    </p>
                  </div>
                  <div>
                    <span className="text-[10px] text-slate-500">WHE (%)</span>
                    <p className="font-mono font-semibold text-emerald-700">
                      {livePreview.whePercent.toFixed(1)}%
                    </p>
                  </div>
                  <div>
                    <span className="text-[10px] text-slate-500">
                      Plan (Kg)
                    </span>
                    <p className="font-mono font-semibold text-slate-900">
                      {livePreview.planningKemasanKg.toFixed(1)}
                    </p>
                  </div>
                  <div>
                    <span className="text-[10px] text-slate-500">
                      Aktual (Kg)
                    </span>
                    <p className="font-mono font-semibold text-slate-900">
                      {livePreview.aktualBeratKg.toFixed(1)}
                    </p>
                  </div>
                  <div>
                    <span className="text-[10px] text-slate-500">
                      Loss Packing
                    </span>
                    <p className="font-mono font-semibold text-amber-700">
                      {livePreview.lossPacking.toFixed(1)}
                    </p>
                  </div>
                </div>
              </div>
            )}

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setEditor(null)}
                className="cursor-pointer rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
              >
                Batal
              </button>
              <button
                type="submit"
                disabled={isSaving}
                className="cursor-pointer rounded-md bg-slate-900 px-4 py-1.5 text-xs font-medium text-white hover:bg-slate-800 disabled:opacity-50"
              >
                {isSaving ? 'Menyimpan...' : 'Simpan'}
              </button>
            </div>
          </form>
        )}
      </Modal>
    </div>
  )
}
