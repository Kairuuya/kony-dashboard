import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { type FormEvent, useState } from 'react'
import { ErrorBanner } from '../../components/ui/query-states'
import { useToast } from '../../components/ui/toast'
import {
  fetchCycleTimesMaster,
  fetchEmployees,
  fetchWorkCentersMaster,
  upsertCycleTimeMaster,
  upsertEmployee,
  upsertWorkCenterMaster,
} from './api'

type MasterMode = 'employees' | 'work-centers' | 'cycle-times'

interface RepackingMastersPageProps {
  mode: MasterMode
}

export function RepackingMastersPage({ mode }: RepackingMastersPageProps) {
  const queryClient = useQueryClient()
  const toast = useToast()

  // Employee form state
  const [empId, setEmpId] = useState('')
  const [empName, setEmpName] = useState('')
  const [empPos, setEmpPos] = useState('')
  const [empStatus, setEmpStatus] = useState<'active' | 'non'>('active')

  // Work Center form state
  const [wcName, setWcName] = useState('')
  const [wcType, setWcType] = useState<'proses' | 'packing'>('packing')
  const [wcPairing, setWcPairing] = useState('')
  const [wcStatus, setWcStatus] = useState<'active' | 'non'>('active')

  // Cycle Time form state
  const [ctItem, setCtItem] = useState('')
  const [ctWc, setCtWc] = useState('')
  const [ctSec, setCtSec] = useState('')
  const [ctMp, setCtMp] = useState('')
  const [ctBerat, setCtBerat] = useState('')

  const [errorMsg, setErrorMsg] = useState<string | null>(null)

  const employeesQuery = useQuery({
    queryKey: ['repacking', 'masters', 'employees'],
    queryFn: fetchEmployees,
    enabled: mode === 'employees',
  })

  const wcQuery = useQuery({
    queryKey: ['repacking', 'masters', 'work-centers'],
    queryFn: fetchWorkCentersMaster,
    enabled: mode === 'work-centers',
  })

  const ctQuery = useQuery({
    queryKey: ['repacking', 'masters', 'cycle-times'],
    queryFn: fetchCycleTimesMaster,
    enabled: mode === 'cycle-times',
  })

  const saveEmployeeMutation = useMutation({
    mutationFn: upsertEmployee,
    onSuccess: () => {
      toast.success('Master Employee disimpan')
      setEmpId('')
      setEmpName('')
      setEmpPos('')
      setErrorMsg(null)
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (err) =>
      setErrorMsg(
        err instanceof Error ? err.message : 'Gagal menyimpan employee.',
      ),
  })

  const saveWcMutation = useMutation({
    mutationFn: upsertWorkCenterMaster,
    onSuccess: () => {
      toast.success('Master Work Center disimpan')
      setWcName('')
      setWcPairing('')
      setErrorMsg(null)
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (err) =>
      setErrorMsg(
        err instanceof Error ? err.message : 'Gagal menyimpan work center.',
      ),
  })

  const saveCtMutation = useMutation({
    mutationFn: upsertCycleTimeMaster,
    onSuccess: () => {
      toast.success('Master Cycle Time disimpan')
      setCtItem('')
      setCtWc('')
      setCtSec('')
      setCtMp('')
      setCtBerat('')
      setErrorMsg(null)
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (err) =>
      setErrorMsg(
        err instanceof Error ? err.message : 'Gagal menyimpan cycle time.',
      ),
  })

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setErrorMsg(null)

    if (mode === 'employees') {
      if (!empId.trim() || !empName.trim()) {
        setErrorMsg('Employee ID dan Nama wajib diisi (tidak boleh kosong).')
        return
      }
      saveEmployeeMutation.mutate({
        id: empId.trim(),
        name: empName.trim(),
        position: empPos.trim(),
        status: empStatus,
      })
      return
    }

    if (mode === 'work-centers') {
      if (!wcName.trim()) {
        setErrorMsg('Work Center wajib diisi.')
        return
      }
      saveWcMutation.mutate({
        workCenter: wcName.trim(),
        machineType: wcType,
        pairingWorkCenter: wcPairing.trim(),
        status: wcStatus,
      })
      return
    }

    const sec = Number(ctSec)
    const mp = Number(ctMp)
    const berat = Number(ctBerat)
    if (!ctItem.trim() || !ctWc.trim() || sec <= 0 || mp <= 0 || berat <= 0) {
      setErrorMsg(
        'Semua kolom Master Cycle Time wajib diisi dan bernilai > 0 (tanpa fallback).',
      )
      return
    }
    saveCtMutation.mutate({
      itemNumber: ctItem.trim(),
      workCenter: ctWc.trim(),
      cycleTimeSec: sec,
      mp,
      beratPerKemasan: berat,
    })
  }

  const title =
    mode === 'employees'
      ? 'Master Employee'
      : mode === 'work-centers'
        ? 'Master Work Center'
        : 'Master Cycle Time & Kemasan'

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-slate-900">
          {title}
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Data master wajib lengkap sebelum kalkulasi Repacking berjalan (tidak
          ada fallback otomatis).
        </p>
      </div>

      {(employeesQuery.error || wcQuery.error || ctQuery.error) && (
        <ErrorBanner message="Gagal memuat master data." />
      )}

      <form
        onSubmit={handleSubmit}
        className="rounded-xl border border-slate-200 bg-white p-5 space-y-4"
      >
        <h2 className="text-sm font-semibold text-slate-900">
          Tambah / Update {title}
        </h2>
        {errorMsg && (
          <div
            role="alert"
            className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-800"
          >
            {errorMsg}
          </div>
        )}

        {mode === 'employees' && (
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-4">
            <input
              type="text"
              placeholder="Employee ID *"
              value={empId}
              onChange={(e) => setEmpId(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
            <input
              type="text"
              placeholder="Nama Employee *"
              value={empName}
              onChange={(e) => setEmpName(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
            <input
              type="text"
              placeholder="Position"
              value={empPos}
              onChange={(e) => setEmpPos(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
            <select
              value={empStatus}
              onChange={(e) => setEmpStatus(e.target.value as 'active' | 'non')}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            >
              <option value="active">Active</option>
              <option value="non">Non-Active</option>
            </select>
          </div>
        )}

        {mode === 'work-centers' && (
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-4">
            <input
              type="text"
              placeholder="Work Center *"
              value={wcName}
              onChange={(e) => setWcName(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
            <select
              value={wcType}
              onChange={(e) =>
                setWcType(e.target.value as 'proses' | 'packing')
              }
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            >
              <option value="packing">Packing</option>
              <option value="proses">Proses</option>
            </select>
            <input
              type="text"
              placeholder="Pairing Work Center"
              value={wcPairing}
              onChange={(e) => setWcPairing(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
            <select
              value={wcStatus}
              onChange={(e) => setWcStatus(e.target.value as 'active' | 'non')}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            >
              <option value="active">Active</option>
              <option value="non">Non-Active</option>
            </select>
          </div>
        )}

        {mode === 'cycle-times' && (
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-5">
            <input
              type="text"
              placeholder="Item Number *"
              value={ctItem}
              onChange={(e) => setCtItem(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
            <input
              type="text"
              placeholder="Work Center *"
              value={ctWc}
              onChange={(e) => setCtWc(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
            <input
              type="number"
              step="any"
              placeholder="Cycle Time (detik) *"
              value={ctSec}
              onChange={(e) => setCtSec(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
            <input
              type="number"
              step="any"
              placeholder="MP (Man Power) *"
              value={ctMp}
              onChange={(e) => setCtMp(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
            <input
              type="number"
              step="any"
              placeholder="Berat / Kemasan (Kg) *"
              value={ctBerat}
              onChange={(e) => setCtBerat(e.target.value)}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs"
            />
          </div>
        )}

        <div className="flex justify-end">
          <button
            type="submit"
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg bg-slate-900 px-4 py-2 text-xs font-medium text-white hover:bg-slate-800"
          >
            <Plus className="h-3.5 w-3.5" />
            Simpan Master
          </button>
        </div>
      </form>

      <div className="rounded-xl border border-slate-200 bg-white overflow-x-auto">
        {mode === 'employees' && (
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-200 bg-slate-50 text-[11px] uppercase text-slate-500">
              <tr>
                <th className="px-4 py-2.5">Employee ID</th>
                <th className="px-4 py-2.5">Name</th>
                <th className="px-4 py-2.5">Position</th>
                <th className="px-4 py-2.5">Status</th>
                <th className="px-4 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {(employeesQuery.data ?? []).map((e) => (
                <tr key={e.id}>
                  <td className="px-4 py-2.5 font-mono">{e.id}</td>
                  <td className="px-4 py-2.5 font-medium">{e.name}</td>
                  <td className="px-4 py-2.5">{e.position}</td>
                  <td className="px-4 py-2.5">{e.status}</td>
                  <td className="px-4 py-2.5 text-right">
                    <button
                      type="button"
                      onClick={() => {
                        setEmpId(e.id)
                        setEmpName(e.name)
                        setEmpPos(e.position)
                        setEmpStatus(e.status)
                      }}
                      className="cursor-pointer text-blue-600 hover:underline"
                    >
                      Edit
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}

        {mode === 'work-centers' && (
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-200 bg-slate-50 text-[11px] uppercase text-slate-500">
              <tr>
                <th className="px-4 py-2.5">Work Center</th>
                <th className="px-4 py-2.5">Machine Type</th>
                <th className="px-4 py-2.5">Pairing Work Center</th>
                <th className="px-4 py-2.5">Status</th>
                <th className="px-4 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {(wcQuery.data ?? []).map((wc) => (
                <tr key={wc.id}>
                  <td className="px-4 py-2.5 font-medium">{wc.workCenter}</td>
                  <td className="px-4 py-2.5">{wc.machineType}</td>
                  <td className="px-4 py-2.5">{wc.pairingWorkCenter || '—'}</td>
                  <td className="px-4 py-2.5">{wc.status}</td>
                  <td className="px-4 py-2.5 text-right">
                    <button
                      type="button"
                      onClick={() => {
                        setWcName(wc.workCenter)
                        setWcType(wc.machineType)
                        setWcPairing(wc.pairingWorkCenter)
                        setWcStatus(wc.status)
                      }}
                      className="cursor-pointer text-blue-600 hover:underline"
                    >
                      Edit
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}

        {mode === 'cycle-times' && (
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-200 bg-slate-50 text-[11px] uppercase text-slate-500">
              <tr>
                <th className="px-4 py-2.5">Item Number</th>
                <th className="px-4 py-2.5">Work Center</th>
                <th className="px-4 py-2.5 text-right">Cycle Time (s)</th>
                <th className="px-4 py-2.5 text-right">MP</th>
                <th className="px-4 py-2.5 text-right">Berat / Kemasan (Kg)</th>
                <th className="px-4 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {(ctQuery.data ?? []).map((ct) => (
                <tr key={ct.id}>
                  <td className="px-4 py-2.5 font-mono">{ct.itemNumber}</td>
                  <td className="px-4 py-2.5">{ct.workCenter}</td>
                  <td className="px-4 py-2.5 text-right tabular-nums">
                    {ct.cycleTimeSec}
                  </td>
                  <td className="px-4 py-2.5 text-right tabular-nums">
                    {ct.mp}
                  </td>
                  <td className="px-4 py-2.5 text-right tabular-nums">
                    {ct.beratPerKemasan}
                  </td>
                  <td className="px-4 py-2.5 text-right">
                    <button
                      type="button"
                      onClick={() => {
                        setCtItem(ct.itemNumber)
                        setCtWc(ct.workCenter)
                        setCtSec(String(ct.cycleTimeSec))
                        setCtMp(String(ct.mp))
                        setCtBerat(String(ct.beratPerKemasan))
                      }}
                      className="cursor-pointer text-blue-600 hover:underline"
                    >
                      Edit
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  )
}
