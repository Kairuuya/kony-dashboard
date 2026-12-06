import { SortableTableHeaders } from '../../components/ui/sortable-table-headers'
import { type SortColumn, useTableSort } from '../../hooks/use-table-sort'
import { PaginationBar } from '../../components/ui/pagination-bar'
import {
  selectionMenuActions,
  useTableActionMenu,
} from '../../components/ui/table-action-menu'
import { useTablePage } from '../../hooks/use-table-page'
import { useTableSelection } from '../../hooks/use-table-selection'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useMemo, useState } from 'react'
import { DeleteConfirmation } from '../../components/ui/delete-confirmation'
import { Modal } from '../../components/ui/modal'
import { ReferenceInput } from '../../components/ui/reference-input'
import { useDebouncedValue } from '../../hooks/use-debounced-value'
import { referenceKey } from '../../lib/reference-search'
import { ErrorBanner } from '../../components/ui/query-states'
import {
  BulkDeleteDialog,
  TableFilterBar,
} from '../../components/ui/table-filter-bar'
import { useToast } from '../../components/ui/toast'
import {
  deleteRepackingRecord,
  fetchCycleTimesMaster,
  fetchRepackingOrders,
  fetchEmployees,
  fetchWorkCentersMaster,
  upsertCycleTimeMaster,
  upsertEmployee,
  upsertWorkCenterMaster,
} from './api'

import type { Employee, MasterCycleTime, WorkCenterMaster } from './types'

type MasterMode = 'employees' | 'work-centers' | 'cycle-times'

interface RepackingMastersPageProps {
  mode: MasterMode
}

export function RepackingMastersPage({ mode }: RepackingMastersPageProps) {
  const actions = useTableActionMenu()
  const [confirmDelete, setConfirmDelete] = useState(false)
  const queryClient = useQueryClient()
  const toast = useToast()

  // Employee form state
  const [empId, setEmpId] = useState('')
  const [empName, setEmpName] = useState('')
  const [empPos, setEmpPos] = useState('')
  const [empStatus, setEmpStatus] = useState<'active' | 'non'>('active')

  // Work Center form state
  const [wcName, setWcName] = useState('')
  const [wcStatus, setWcStatus] = useState<'active' | 'non'>('active')

  // Cycle Time form state
  const [ctItem, setCtItem] = useState('')
  const [ctWc, setCtWc] = useState('')
  const [ctSec, setCtSec] = useState('')
  const [ctMp, setCtMp] = useState('')
  const [ctBerat, setCtBerat] = useState('')

  const [editorMode, setEditorMode] = useState<MasterMode | null>(null)
  const [editing, setEditing] = useState<{
    id: string | number
    label: string
  } | null>(null)
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [workCenterFilter, setWorkCenterFilter] = useState('')
  const [bulkDeleteOpen, setBulkDeleteOpen] = useState(false)
  const [bulkDeletePending, setBulkDeletePending] = useState(false)
  const [bulkDeleteError, setBulkDeleteError] = useState('')
  const formOpen = editorMode === mode
  const searchKey = useDebouncedValue(referenceKey(search))
  const selectionScope = JSON.stringify([
    mode,
    searchKey,
    statusFilter,
    workCenterFilter,
  ])
  const selection = useTableSelection<string>(selectionScope)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)

  const employeesQuery = useQuery({
    queryKey: ['repacking', 'masters', 'employees'],
    queryFn: fetchEmployees,
    enabled: mode === 'employees',
  })

  const wcQuery = useQuery({
    queryKey: ['repacking', 'masters', 'work-centers'],
    queryFn: fetchWorkCentersMaster,
    enabled: mode === 'work-centers' || (mode === 'cycle-times' && formOpen),
  })

  const ctQuery = useQuery({
    queryKey: ['repacking', 'masters', 'cycle-times'],
    queryFn: fetchCycleTimesMaster,
    enabled: mode === 'cycle-times',
  })

  const ordersQuery = useQuery({
    queryKey: ['repacking', 'orders'],
    queryFn: fetchRepackingOrders,
    enabled: mode === 'cycle-times' && formOpen && !editing,
  })
  const itemReferences = useMemo(
    () =>
      (ordersQuery.data ?? [])
        .map((order) => ({
          value: order.itemNumber,
          subtitle: order.itemName,
        }))
        .filter((option) => option.value),
    [ordersQuery.data],
  )
  const centerReferences = useMemo(
    () =>
      (wcQuery.data ?? [])
        .filter((center) => center.status === 'active')
        .map((center) => ({ value: center.workCenter, subtitle: 'Packing' })),
    [wcQuery.data],
  )
  const masterReferences = useMemo(() => {
    if (mode === 'employees') {
      return (employeesQuery.data ?? []).map((employee) => ({
        value: employee.id,
        subtitle: employee.name,
        searchText: employee.position,
      }))
    }
    if (mode === 'work-centers') return centerReferences
    return (ctQuery.data ?? []).map((cycle) => ({
      value: cycle.itemNumber + ' · ' + cycle.workCenter,
      subtitle: cycle.itemName || cycle.cycleTimeSec + ' detik',
    }))
  }, [mode, employeesQuery.data, centerReferences, ctQuery.data])

  const matchesSearch = (...values: string[]) =>
    !searchKey || referenceKey(values.join(' ')).includes(searchKey)

  const filteredEmployees = (employeesQuery.data ?? []).filter(
    (item) =>
      matchesSearch(item.id, item.name, item.position) &&
      (!statusFilter || item.status === statusFilter),
  )
  const filteredCenters = (wcQuery.data ?? []).filter(
    (item) =>
      matchesSearch(item.workCenter) &&
      (!statusFilter || item.status === statusFilter),
  )
  const filteredCycles = (ctQuery.data ?? []).filter(
    (item) =>
      matchesSearch(item.itemName ?? '', item.itemNumber, item.workCenter) &&
      (!workCenterFilter || item.workCenter === workCenterFilter),
  )
  const filteredRows =
    mode === 'employees'
      ? filteredEmployees
      : mode === 'work-centers'
        ? filteredCenters
        : filteredCycles
  const selectableRowIds = filteredRows.map((item) => `${mode}:${item.id}`)
  const employeeColumns: SortColumn<Employee>[] = [
    { label: 'Employee ID', value: (row) => row.id },
    { label: 'Name', value: (row) => row.name },
    { label: 'Position', value: (row) => row.position },
    { label: 'Status', value: (row) => row.status },
  ]
  const centerColumns: SortColumn<WorkCenterMaster>[] = [
    { label: 'Work Center', value: (row) => row.workCenter },
    { label: 'Machine Type', value: (row) => row.machineType },
    { label: 'Status', value: (row) => row.status },
  ]
  const cycleColumns: SortColumn<MasterCycleTime>[] = [
    {
      label: 'Item Packing',
      value: (row) =>
        row.itemName ||
        (!/^\d+$/.test(row.itemNumber) ? row.itemNumber : undefined),
    },
    {
      label: 'Item Number',
      value: (row) =>
        /^\d+$/.test(row.itemNumber) || row.itemName
          ? row.itemNumber
          : undefined,
    },
    { label: 'Work Center', value: (row) => row.workCenter },
    {
      label: 'CT Standard (s)',
      value: (row) => row.cycleTimeSec,
      numeric: true,
    },
    { label: 'MP Minimum', value: (row) => row.mp, numeric: true },
    {
      label: 'Berat/Kms (Kg)',
      value: (row) => row.beratPerKemasan,
      numeric: true,
    },
  ]
  const employeeSort = useTableSort(filteredEmployees, employeeColumns)
  const centerSort = useTableSort(filteredCenters, centerColumns)
  const cycleSort = useTableSort(filteredCycles, cycleColumns)
  const employeePage = useTablePage(
    employeeSort.rows,
    JSON.stringify([selectionScope, employeeSort.key]),
  )
  const centerPage = useTablePage(
    centerSort.rows,
    JSON.stringify([selectionScope, centerSort.key]),
  )
  const cyclePage = useTablePage(
    cycleSort.rows,
    JSON.stringify([selectionScope, cycleSort.key]),
  )
  const currentPage =
    mode === 'employees'
      ? employeePage
      : mode === 'work-centers'
        ? centerPage
        : cyclePage

  const pageIds = currentPage.rows.map((item) => `${mode}:${item.id}`)
  const selectionActions = selectionMenuActions({
    canSelectAll:
      selectableRowIds.length > 0 && !selection.allSelected(selectableRowIds),
    selectAll: () => selection.toggleAll(selectableRowIds, true),
    selectPage:
      pageIds.length && !selection.allSelected(pageIds)
        ? () => selection.toggleAll(pageIds, true)
        : undefined,
    invertPage: pageIds.length ? () => selection.invert(pageIds) : undefined,
    clear: selection.selected.size ? selection.clear : undefined,
    remove: selection.selected.size ? confirmSelectedDelete : undefined,
  })

  function editEmployee(item: Employee, deleting = false) {
    openEdit(item.id, item.name, deleting)
    setEmpId(item.id)
    setEmpName(item.name)
    setEmpPos(item.position)
    setEmpStatus(item.status)
  }

  function editCenter(item: WorkCenterMaster, deleting = false) {
    openEdit(item.id, item.workCenter, deleting)
    setWcName(item.workCenter)
    setWcStatus(item.status)
  }

  function editCycle(item: MasterCycleTime, deleting = false) {
    openEdit(item.id, item.itemNumber + ' / ' + item.workCenter, deleting)
    setCtItem(item.itemNumber)
    setCtWc(item.workCenter)
    setCtSec(String(item.cycleTimeSec))
    setCtMp(String(item.mp))
    setCtBerat(String(item.beratPerKemasan))
  }

  function masterActions(edit: (deleting?: boolean) => void) {
    if (selection.selected.size) return actions.rowActions(selectionActions)
    return actions.rowActions([
      { label: 'Tambah master', run: openAdd },
      { label: 'Edit master', run: () => edit() },
      { label: 'Hapus master', danger: true, run: () => edit(true) },
      ...selectionActions,
    ])
  }

  function openAdd() {
    setConfirmDelete(false)
    setEditing(null)
    setErrorMsg(null)
    setEmpId('')
    setEmpName('')
    setEmpPos('')
    setEmpStatus('active')
    setWcName('')
    setWcStatus('active')
    setCtItem('')
    setCtWc('')
    setCtSec('')
    setCtMp('')
    setCtBerat('')
    setEditorMode(mode)
  }

  function openEdit(id: string | number, label: string, deleting = false) {
    setConfirmDelete(deleting)
    setEditing({ id, label })
    setErrorMsg(null)
    setEditorMode(mode)
  }

  const deleteMutation = useMutation({
    mutationFn: deleteRepackingRecord,
    onSuccess: () => {
      setEditorMode(null)
      toast.success('Master dihapus')
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (error) => setErrorMsg(error.message),
  })

  function confirmSelectedDelete() {
    setBulkDeleteError('')
    setBulkDeleteOpen(true)
  }

  async function deleteSelectedMasters() {
    if (selection.selected.size === 0) return
    setBulkDeletePending(true)
    setBulkDeleteError('')
    const selected = [...selection.selected]
    const type =
      mode === 'employees'
        ? 'masters/employees'
        : mode === 'work-centers'
          ? 'masters/work-centers'
          : 'masters/cycle-times'
    const results = await Promise.allSettled(
      selected.map((key) =>
        deleteRepackingRecord({ type, id: key.slice(mode.length + 1) }),
      ),
    )
    const failed = selected.filter(
      (_, index) => results[index]?.status === 'rejected',
    )
    const deletedCount = selected.length - failed.length
    selection.replace(failed)
    await queryClient.invalidateQueries({ queryKey: ['repacking'] })
    setBulkDeletePending(false)
    if (failed.length) {
      setBulkDeleteError(
        `${deletedCount} master terhapus; ${failed.length} gagal. Data yang masih dipakai tidak dapat dihapus.`,
      )
      toast.error(
        `${deletedCount} master terhapus, ${failed.length} gagal dihapus`,
      )
    } else {
      setBulkDeleteOpen(false)
      toast.success(`${deletedCount} master dihapus`)
    }
  }

  const saveEmployeeMutation = useMutation({
    mutationFn: upsertEmployee,
    onSuccess: () => {
      toast.success('Master Employee disimpan')
      setEditorMode(null)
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
      setEditorMode(null)
      setWcName('')
      setErrorMsg(null)
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (err) =>
      setErrorMsg(
        err instanceof Error ? err.message : 'Gagal menyimpan Work Center.',
      ),
  })

  const saveCtMutation = useMutation({
    mutationFn: upsertCycleTimeMaster,
    onSuccess: () => {
      toast.success('Master CT Standard disimpan')
      setEditorMode(null)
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
        err instanceof Error ? err.message : 'Gagal menyimpan CT Standard.',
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
        machineType: 'packing',
        pairingWorkCenter: '',
        status: wcStatus,
      })
      return
    }

    const sec = Number(ctSec)
    const mp = Number(ctMp)
    const berat = Number(ctBerat)
    if (!ctItem.trim() || !ctWc.trim() || sec <= 0 || mp <= 0 || berat <= 0) {
      setErrorMsg(
        'CT Standard, MP minimum, dan Berat/Kms wajib diisi dengan nilai lebih dari 0.',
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
        : 'Master CT Standard & Berat/Kms'

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-xl font-semibold tracking-tight text-slate-900">
          {title}
        </h1>
      </div>
      <TableFilterBar
        add={{ label: 'Tambah master', run: openAdd }}
        selection={{
          selectedCount: selection.selected.size,
          actions: selectionActions,
          totalCount: selectableRowIds.length,
          allSelected: selection.allSelected(selectableRowIds),
          onToggleAll: (checked) =>
            selection.toggleAll(selectableRowIds, checked),
          onClear: selection.clear,
          onDelete: confirmSelectedDelete,
        }}
      >
        <div className="min-w-52 flex-1">
          <ReferenceInput
            type="search"
            label="Cari di master"
            value={search}
            references={masterReferences}
            onChange={setSearch}
          />
        </div>
        {(mode === 'employees' || mode === 'work-centers') && (
          <label className="grid gap-1">
            Status
            <select
              value={statusFilter}
              onChange={(event) => setStatusFilter(event.target.value)}
              className="rounded border border-slate-200 px-2 py-1.5"
            >
              <option value="">Semua status</option>
              <option value="active">Active</option>
              <option value="non">Non-Active</option>
            </select>
          </label>
        )}
        {mode === 'cycle-times' && (
          <label className="grid gap-1">
            Work Center
            <select
              value={workCenterFilter}
              onChange={(event) => setWorkCenterFilter(event.target.value)}
              className="rounded border border-slate-200 px-2 py-1.5"
            >
              <option value="">Semua Work Center</option>
              {[...new Set((ctQuery.data ?? []).map((item) => item.workCenter))]
                .sort()
                .map((workCenter) => (
                  <option key={workCenter}>{workCenter}</option>
                ))}
            </select>
          </label>
        )}
      </TableFilterBar>

      {(employeesQuery.error || wcQuery.error || ctQuery.error) && (
        <ErrorBanner message="Gagal memuat master data." />
      )}

      <Modal
        open={formOpen}
        wide={mode === 'cycle-times'}
        title={(editing ? 'Edit ' : 'Tambah ') + title}
        description={editing?.label}
        onClose={() => {
          if (!deleteMutation.isPending) setEditorMode(null)
        }}
      >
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
                readOnly={editing !== null}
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
                onChange={(e) =>
                  setEmpStatus(e.target.value as 'active' | 'non')
                }
                className="rounded-md border border-slate-200 px-3 py-2 text-xs"
              >
                <option value="active">Active</option>
                <option value="non">Non-Active</option>
              </select>
            </div>
          )}

          {mode === 'work-centers' && (
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <input
                type="text"
                placeholder="Work Center Packing *"
                value={wcName}
                readOnly={editing !== null}
                onChange={(e) => setWcName(e.target.value)}
                className="rounded-md border border-slate-200 px-3 py-2 text-xs"
              />
              <select
                value={wcStatus}
                onChange={(e) =>
                  setWcStatus(e.target.value as 'active' | 'non')
                }
                className="rounded-md border border-slate-200 px-3 py-2 text-xs"
              >
                <option value="active">Active</option>
                <option value="non">Non-Active</option>
              </select>
            </div>
          )}

          {mode === 'cycle-times' && (
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-5">
              {editing ? (
                <>
                  <input
                    aria-label="Item Number"
                    readOnly
                    value={ctItem}
                    className="rounded-md border border-slate-200 px-3 py-2 text-xs"
                  />
                  <input
                    aria-label="Work Center Packing"
                    readOnly
                    value={ctWc}
                    className="rounded-md border border-slate-200 px-3 py-2 text-xs"
                  />
                </>
              ) : (
                <>
                  <ReferenceInput
                    label="Item Number"
                    value={ctItem}
                    references={itemReferences}
                    onChange={setCtItem}
                    isLoading={ordersQuery.isLoading}
                  />
                  <ReferenceInput
                    label="Work Center Packing"
                    value={ctWc}
                    references={centerReferences}
                    onChange={setCtWc}
                    isLoading={wcQuery.isLoading}
                  />
                </>
              )}
              <input
                type="number"
                step="any"
                placeholder="CT Standard (s) *"
                value={ctSec}
                onChange={(e) => setCtSec(e.target.value)}
                className="rounded-md border border-slate-200 px-3 py-2 text-xs"
              />
              <input
                type="number"
                step="any"
                placeholder="MP minimum *"
                value={ctMp}
                onChange={(e) => setCtMp(e.target.value)}
                className="rounded-md border border-slate-200 px-3 py-2 text-xs"
              />
              <input
                type="number"
                step="any"
                placeholder="Berat/Kms (Kg) *"
                value={ctBerat}
                onChange={(e) => setCtBerat(e.target.value)}
                className="rounded-md border border-slate-200 px-3 py-2 text-xs"
              />
            </div>
          )}

          {editing && (
            <DeleteConfirmation
              defaultOpen={confirmDelete}
              key={editing.id}
              label="Hapus master"
              description={'Hapus master ' + editing.label + '?'}
              pending={deleteMutation.isPending}
              onDelete={() => {
                setErrorMsg(null)
                const type =
                  mode === 'employees'
                    ? 'masters/employees'
                    : mode === 'work-centers'
                      ? 'masters/work-centers'
                      : 'masters/cycle-times'
                deleteMutation.mutate({ type, id: editing.id })
              }}
            />
          )}
          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setEditorMode(null)}
              disabled={deleteMutation.isPending}
              className="rounded-md border border-slate-200 px-3 py-2 text-xs font-medium text-slate-700"
            >
              Batal
            </button>
            <button
              type="submit"
              disabled={
                deleteMutation.isPending ||
                saveEmployeeMutation.isPending ||
                saveWcMutation.isPending ||
                saveCtMutation.isPending
              }
              className="rounded-md bg-slate-900 px-4 py-2 text-xs font-semibold text-white disabled:opacity-50"
            >
              Simpan master
            </button>
          </div>
        </form>
      </Modal>

      <div className="rounded-xl border border-slate-200 bg-white overflow-x-auto">
        {mode === 'employees' && (
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-200 bg-slate-50 text-[11px] uppercase text-slate-500">
              <tr>
                <SortableTableHeaders
                  columns={employeeColumns}
                  sort={employeeSort.sort}
                  onSort={employeeSort.toggle}
                  className="px-3 py-2"
                />
                <th className="px-4 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {employeePage.rows.map((e) => (
                <tr
                  key={e.id}
                  {...masterActions((deleting) => editEmployee(e, deleting))}
                >
                  <td className="px-4 py-2.5 font-mono">
                    <input
                      type="checkbox"
                      aria-label={`Pilih employee ${e.id}`}
                      checked={selection.selected.has(`employees:${e.id}`)}
                      onChange={(event) =>
                        selection.toggle(
                          `employees:${e.id}`,
                          event.currentTarget.checked,
                        )
                      }
                      className="mr-2 accent-slate-700"
                    />
                    {e.id}
                  </td>
                  <td className="px-4 py-2.5 font-medium">{e.name}</td>
                  <td className="px-4 py-2.5">{e.position}</td>
                  <td className="px-4 py-2.5">{e.status}</td>
                  <td className="px-4 py-2.5 text-right">
                    <button
                      type="button"
                      onClick={() => editEmployee(e)}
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
                <SortableTableHeaders
                  columns={centerColumns}
                  sort={centerSort.sort}
                  onSort={centerSort.toggle}
                  className="px-3 py-2"
                />
                <th className="px-4 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {centerPage.rows.map((wc) => (
                <tr
                  key={wc.id}
                  {...masterActions((deleting) => editCenter(wc, deleting))}
                >
                  <td className="px-4 py-2.5 font-medium">
                    <input
                      type="checkbox"
                      aria-label={`Pilih Work Center ${wc.workCenter}`}
                      checked={selection.selected.has(`work-centers:${wc.id}`)}
                      onChange={(event) =>
                        selection.toggle(
                          `work-centers:${wc.id}`,
                          event.currentTarget.checked,
                        )
                      }
                      className="mr-2 accent-slate-700"
                    />
                    {wc.workCenter}
                  </td>
                  <td className="px-4 py-2.5">{wc.machineType}</td>
                  <td className="px-4 py-2.5">{wc.status}</td>
                  <td className="px-4 py-2.5 text-right">
                    <button
                      type="button"
                      onClick={() => editCenter(wc)}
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
                <SortableTableHeaders
                  columns={cycleColumns}
                  sort={cycleSort.sort}
                  onSort={cycleSort.toggle}
                  className="px-3 py-2"
                />
                <th className="px-4 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {cyclePage.rows.map((ct) => (
                <tr
                  key={ct.id}
                  {...masterActions((deleting) => editCycle(ct, deleting))}
                >
                  <td className="px-4 py-2.5 font-medium">
                    <input
                      type="checkbox"
                      aria-label={`Pilih CT Standard ${ct.itemNumber} ${ct.workCenter}`}
                      checked={selection.selected.has(`cycle-times:${ct.id}`)}
                      onChange={(event) =>
                        selection.toggle(
                          `cycle-times:${ct.id}`,
                          event.currentTarget.checked,
                        )
                      }
                      className="mr-2 accent-slate-700"
                    />
                    {ct.itemName ||
                      (/^\d+$/.test(ct.itemNumber)
                        ? 'Nama belum ada di ERP'
                        : ct.itemNumber)}
                  </td>
                  <td className="px-4 py-2.5 font-mono">
                    {/^\d+$/.test(ct.itemNumber) || ct.itemName
                      ? ct.itemNumber
                      : '—'}
                  </td>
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
                      onClick={() => editCycle(ct)}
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
      <BulkDeleteDialog
        open={bulkDeleteOpen}
        count={selection.selected.size}
        label="master"
        pending={bulkDeletePending}
        error={bulkDeleteError}
        onClose={() => setBulkDeleteOpen(false)}
        onConfirm={() => void deleteSelectedMasters()}
      />
      {currentPage.pagination.totalItems > 0 && (
        <PaginationBar language="id" {...currentPage.pagination} />
      )}
      {actions.menu}
    </div>
  )
}
