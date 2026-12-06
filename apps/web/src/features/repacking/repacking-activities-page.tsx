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
import { ErrorBanner } from '../../components/ui/query-states'
import { ReferenceInput } from '../../components/ui/reference-input'
import { useToast } from '../../components/ui/toast'
import {
  BulkDeleteDialog,
  TableFilterBar,
} from '../../components/ui/table-filter-bar'
import {
  deleteRepackingRecord,
  fetchPackingActivities,
  fetchPackingActivityStandards,
  fetchRepackingOrders,
  fetchEmployees,
  fetchWorkCentersMaster,
  savePackingActivity,
  savePackingActivityStandard,
} from './api'
import type { PackingActivityLog, PackingActivityStandard } from './types'

type Editor =
  | { kind: 'log'; value?: PackingActivityLog }
  | { kind: 'standard'; value?: PackingActivityStandard }
const field =
  'mt-1 block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900'
const submit =
  'rounded-md bg-slate-900 px-4 py-2 text-xs font-semibold text-white disabled:opacity-50'
const number = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 2 })
const centerNumber = (center: string) =>
  center
    .toUpperCase()
    .replace(/[-\s]+/g, '')
    .replace(/^[A-Z]+/, '')

export function RepackingActivitiesPage() {
  const actions = useTableActionMenu()
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [tab, setTab] = useState<Editor['kind']>('log')
  const [editor, setEditor] = useState<Editor>()
  const [error, setError] = useState('')
  const [center, setCenter] = useState('')
  const [mode, setMode] = useState<'' | 'packing' | 'proses'>('')
  const [standardId, setStandardId] = useState(0)
  const [occurrences, setOccurrences] = useState('1')
  const [activityDate, setActivityDate] = useState('')
  const [activityEmployeeNames, setActivityEmployeeNames] = useState<string[]>(
    [],
  )
  const [employeeSearch, setEmployeeSearch] = useState('')
  const [orderSearch, setOrderSearch] = useState('')
  const [rawAxId, setRawAxId] = useState<number>()
  const [search, setSearch] = useState('')
  const [dateFrom, setDateFrom] = useState('')
  const [dateTo, setDateTo] = useState('')
  const [centerFilter, setCenterFilter] = useState('')
  const [bulkDeleteOpen, setBulkDeleteOpen] = useState(false)
  const [bulkDeletePending, setBulkDeletePending] = useState(false)
  const [bulkDeleteError, setBulkDeleteError] = useState('')
  const selectionScope = JSON.stringify([
    tab,
    search,
    dateFrom,
    dateTo,
    centerFilter,
  ])
  const selection = useTableSelection<string>(selectionScope)

  const client = useQueryClient()
  const toast = useToast()
  const logs = useQuery({
    queryKey: ['repacking', 'activities'],
    queryFn: fetchPackingActivities,
  })
  const standards = useQuery({
    queryKey: ['repacking', 'activities', 'standards'],
    queryFn: fetchPackingActivityStandards,
  })
  const centers = useQuery({
    queryKey: ['repacking', 'masters', 'work-centers'],
    queryFn: fetchWorkCentersMaster,
  })
  const orders = useQuery({
    queryKey: ['repacking', 'orders'],
    queryFn: fetchRepackingOrders,
    enabled: editor?.kind === 'log',
  })
  const employees = useQuery({
    queryKey: ['repacking', 'masters', 'employees'],
    queryFn: fetchEmployees,
    enabled: editor?.kind === 'log',
  })
  const activeCenters = (centers.data ?? []).filter(
    (item) =>
      item.status === 'active' &&
      item.machineType === 'packing' &&
      /^(29|73|79|80|81|82|92)$/.test(centerNumber(item.workCenter)),
  )
  const orderReferences = (orders.data ?? [])
    .filter(
      (order) =>
        order.rawAxId !== undefined &&
        order.workCenter.toUpperCase().replace(/[-\s]+/g, '') ===
          center.toUpperCase().replace(/[-\s]+/g, ''),
    )
    .map((order) => ({
      id: order.rawAxId,
      value:
        order.production +
        (order.productionBatch ? ' · ' + order.productionBatch : ''),
      subtitle: order.itemName,
    }))
  const activityEmployeeReferences = useMemo(() => {
    const employeeById = new Map(
      (employees.data ?? []).map((employee) => [employee.id, employee]),
    )
    const onOrdersToday = new Set<string>()
    for (const order of orders.data ?? []) {
      if (order.scheduleDate !== activityDate) continue
      for (const id of order.employeeIds ?? []) {
        const name = employeeById.get(id)?.name
        if (name) onOrdersToday.add(name)
      }
      const fallback =
        employeeById.get(order.employeeId)?.name ?? order.employeeName
      if (fallback) onOrdersToday.add(fallback)
    }
    const activeEmployees = (employees.data ?? []).filter(
      (employee) => employee.status === 'active',
    )
    const references = [
      ...[...onOrdersToday].map((name) => ({
        value: name,
        subtitle: 'Tercatat di order pada tanggal ini',
      })),
      ...activeEmployees
        .filter((employee) => !onOrdersToday.has(employee.name))
        .map((employee) => ({
          value: employee.name,
          subtitle: employee.id,
          searchText: employee.position,
        })),
    ]
    for (const name of activityEmployeeNames) {
      if (!references.some((reference) => reference.value === name)) {
        references.unshift({
          value: name,
          subtitle: 'Sudah tercatat di aktivitas',
        })
      }
    }
    return references
  }, [activityDate, activityEmployeeNames, employees.data, orders.data])

  const finished = (message: string) => {
    setEditor(undefined)
    toast.success(message)
    void client.invalidateQueries({ queryKey: ['repacking'] })
  }
  const saveLog = useMutation({
    mutationFn: savePackingActivity,
    onSuccess: () => finished('Catatan aktivitas disimpan'),
    onError: (err) => setError(err.message),
  })
  const saveStandard = useMutation({
    mutationFn: savePackingActivityStandard,
    onSuccess: () => finished('Master aktivitas disimpan'),
    onError: (err) => setError(err.message),
  })
  const remove = useMutation({
    mutationFn: deleteRepackingRecord,
    onSuccess: () => finished('Aktivitas dihapus'),
    onError: (err) => setError(err.message),
  })
  const busy = saveLog.isPending || saveStandard.isPending || remove.isPending

  const filterText = search.trim().toLocaleLowerCase('id-ID')
  const filteredLogs = (logs.data ?? []).filter((item) => {
    const centerMatches =
      !centerFilter ||
      centerNumber(item.workCenter) === centerNumber(centerFilter)
    return (
      (!dateFrom || item.date >= dateFrom) &&
      (!dateTo || item.date <= dateTo) &&
      centerMatches &&
      (!filterText ||
        [item.name, item.workCenter, item.employeeNames?.join(' ') ?? '']
          .join(' ')
          .toLocaleLowerCase('id-ID')
          .includes(filterText))
    )
  })
  const filteredStandards = (standards.data ?? []).filter((item) => {
    const centerMatches =
      !centerFilter ||
      centerNumber(item.workCenter ?? '') === centerNumber(centerFilter)
    return (
      centerMatches &&
      (!filterText ||
        [item.name, item.workCenter ?? '']
          .join(' ')
          .toLocaleLowerCase('id-ID')
          .includes(filterText))
    )
  })
  const selectableRowIds =
    tab === 'log'
      ? filteredLogs.map((item) => `log:${item.id}`)
      : filteredStandards.map((item) => `standard:${item.id}`)
  const logColumns: SortColumn<PackingActivityLog>[] = [
    { label: 'Tanggal', value: (row) => row.date },
    { label: 'Aktivitas', value: (row) => row.name },
    { label: 'Work Center', value: (row) => row.workCenter },
    { label: 'Waktu (s)', value: (row) => row.durationSec },
    { label: 'MP', value: (row) => row.employeeNames?.length ?? 0 },
    { label: 'Nama MP', value: (row) => row.employeeNames?.join(', ') },
  ]
  const standardColumns: SortColumn<PackingActivityStandard>[] = [
    { label: 'Aktivitas', value: (row) => row.name },
    { label: 'Work Center', value: (row) => row.workCenter },
    { label: 'Waktu (s)', value: (row) => row.durationSec },
    { label: 'MP standar', value: (row) => row.mp },
  ]
  const logSort = useTableSort(filteredLogs, logColumns)
  const standardSort = useTableSort(filteredStandards, standardColumns)
  const logPage = useTablePage(
    logSort.rows,
    JSON.stringify([selectionScope, logSort.key]),
  )
  const standardPage = useTablePage(
    standardSort.rows,
    JSON.stringify([selectionScope, standardSort.key]),
  )
  const currentPage = tab === 'log' ? logPage : standardPage

  const pageIds = currentPage.rows.map((item) => `${tab}:${item.id}`)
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

  function activityActions(value: Editor) {
    if (selection.selected.size) return actions.rowActions(selectionActions)
    return actions.rowActions([
      { label: 'Tambah', run: () => open({ kind: value.kind }) },
      { label: 'Edit', run: () => open(value) },
      { label: 'Hapus', danger: true, run: () => open(value, true) },
      ...selectionActions,
    ])
  }

  function confirmSelectedDelete() {
    setBulkDeleteError('')
    setBulkDeleteOpen(true)
  }

  async function deleteSelectedRows() {
    if (selection.selected.size === 0) return
    setBulkDeletePending(true)
    setBulkDeleteError('')
    const selected = [...selection.selected]
    const results = await Promise.allSettled(
      selected.map((key) => {
        const [kind, id] = key.split(':')
        return deleteRepackingRecord({
          type: kind === 'log' ? 'activities' : 'activities/standards',
          id: Number(id),
        })
      }),
    )
    const failed = selected.filter(
      (_, index) => results[index]?.status === 'rejected',
    )
    const deletedCount = selected.length - failed.length
    selection.replace(failed)
    await client.invalidateQueries({ queryKey: ['repacking'] })
    setBulkDeletePending(false)
    if (failed.length) {
      setBulkDeleteError(
        `${deletedCount} data terhapus; ${failed.length} gagal. Master aktivitas yang masih dipakai tidak dapat dihapus.`,
      )
      toast.error(
        `${deletedCount} data terhapus, ${failed.length} gagal dihapus`,
      )
    } else {
      setBulkDeleteOpen(false)
      toast.success(`${deletedCount} data aktivitas dihapus`)
    }
  }

  function open(next: Editor, deleting = false) {
    setConfirmDelete(deleting)
    setError('')
    if (next.kind === 'log') {
      setCenter(next.value?.workCenter ?? '')
      setMode(next.value?.mode ?? 'packing')
      setStandardId(next.value?.standardId ?? 0)
      setOccurrences(String(next.value?.occurrences ?? 1))
      setRawAxId(next.value?.rawAxId)
      setOrderSearch(next.value?.production ?? '')
      setActivityDate(next.value?.date ?? new Date().toISOString().slice(0, 10))
      setActivityEmployeeNames(next.value?.employeeNames ?? [])
      setEmployeeSearch('')
    } else {
      setCenter(next.value?.workCenter ?? '')
    }
    setEditor(next)
  }

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!editor) return
    setError('')
    const fields = new FormData(event.currentTarget)
    if (editor.kind === 'standard') {
      const name = String(fields.get('name') ?? '').trim()
      const durationSec = Number(fields.get('durationSec'))
      const mp = Number(fields.get('mp'))
      if (
        !name ||
        !Number.isFinite(durationSec) ||
        durationSec <= 0 ||
        !Number.isInteger(mp) ||
        mp < 1
      ) {
        setError(
          !name
            ? 'Isi nama aktivitas.'
            : !Number.isFinite(durationSec) || durationSec <= 0
              ? 'Isi waktu (s) lebih dari 0.'
              : 'Isi MP standar dengan bilangan bulat minimal 1.',
        )
        return
      }
      saveStandard.mutate({
        id: editor.value?.id ?? 0,
        name,
        workCenter: center,
        durationSec,
        mp,
      })
      return
    }
    if (orderSearch.trim() && rawAxId === undefined) {
      setError('Pilih order dari daftar, atau kosongkan referensi order.')
      return
    }
    if (!mode) {
      setError('Pilih mode penggunaan Work Center.')
      return
    }
    saveLog.mutate({
      id: editor.value?.id ?? 0,
      date: String(fields.get('date') ?? ''),
      workCenter: center,
      mode,
      standardId,
      occurrences: Number(occurrences),
      employeeNames: activityEmployeeNames,
      rawAxId,
    })
  }

  const dual = /^(73|79)$/.test(centerNumber(center))
  const previousLog = editor?.kind === 'log' ? editor.value : undefined
  const chosen =
    previousLog?.standardId === standardId
      ? previousLog
      : standards.data?.find((item) => item.id === standardId)
  const estimate = chosen
    ? (chosen.durationSec * chosen.mp * Number(occurrences)) / 3600
    : null
  const listError =
    logs.error ?? standards.error ?? centers.error ?? orders.error

  return (
    <div className="space-y-5">
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold text-slate-900">
            Aktivitas Packing
          </h1>
          <p className="mt-1 text-sm text-slate-600">
            Catat prepare material, cuci filter, dan pekerjaan di luar cycle
            time produk.
          </p>
        </div>
      </header>
      <div className="flex gap-2 border-b border-slate-200 pb-2">
        {(['log', 'standard'] as const).map((key) => (
          <button
            key={key}
            type="button"
            aria-pressed={tab === key}
            className={
              tab === key
                ? submit
                : 'rounded-md px-4 py-2 text-xs font-medium text-slate-700 hover:bg-slate-100'
            }
            onClick={() => setTab(key)}
          >
            {key === 'log' ? 'Catatan Aktivitas' : 'Master Aktivitas'}
          </button>
        ))}
      </div>
      <TableFilterBar
        add={{
          label: tab === 'log' ? 'Tambah catatan' : 'Tambah master',
          run: () => open({ kind: tab }),
        }}
        search={search}
        onSearchChange={setSearch}
        searchPlaceholder="Cari aktivitas, Work Center, atau Nama MP"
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
        {tab === 'log' && (
          <>
            <label className="grid gap-1">
              Dari tanggal
              <input
                type="date"
                value={dateFrom}
                max={dateTo || undefined}
                onChange={(event) => setDateFrom(event.target.value)}
                className="rounded border border-slate-200 px-2 py-1.5"
              />
            </label>
            <label className="grid gap-1">
              Sampai tanggal
              <input
                type="date"
                value={dateTo}
                min={dateFrom || undefined}
                onChange={(event) => setDateTo(event.target.value)}
                className="rounded border border-slate-200 px-2 py-1.5"
              />
            </label>
          </>
        )}
        <label className="grid gap-1">
          Work Center
          <select
            value={centerFilter}
            onChange={(event) => setCenterFilter(event.target.value)}
            className="rounded border border-slate-200 px-2 py-1.5"
          >
            <option value="">Semua Work Center</option>
            {(centers.data ?? [])
              .filter((item) => item.machineType === 'packing')
              .map((item) => (
                <option key={item.id} value={item.workCenter}>
                  {item.workCenter}
                </option>
              ))}
          </select>
        </label>
        {(search || dateFrom || dateTo || centerFilter) && (
          <button
            type="button"
            onClick={() => {
              setSearch('')
              setDateFrom('')
              setDateTo('')
              setCenterFilter('')
            }}
            className="px-2 py-1.5 text-slate-700"
          >
            Reset filter
          </button>
        )}
      </TableFilterBar>
      {listError && <ErrorBanner message={listError.message} />}
      {tab === 'log' && standards.data?.length === 0 && (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-slate-200 bg-white p-3 text-xs text-slate-700">
          <p>Master aktivitas tidak ada,tambahkan dahulu.</p>
          <button
            type="button"
            className="font-semibold text-blue-700 underline"
            onClick={() => setTab('standard')}
          >
            Buka Master Aktivitas
          </button>
        </div>
      )}
      <section className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
        {tab === 'log' ? (
          <table className="w-full min-w-max text-left text-xs">
            <thead className="bg-slate-100 text-slate-700">
              <tr>
                <SortableTableHeaders
                  columns={logColumns}
                  sort={logSort.sort}
                  onSort={logSort.toggle}
                  className="p-2"
                />
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {logPage.rows.map((item) => (
                <tr
                  key={item.id}
                  {...activityActions({ kind: 'log', value: item })}
                  title="Klik kanan untuk tambah, edit, atau hapus catatan"
                >
                  <td className="p-3">
                    <input
                      type="checkbox"
                      aria-label={`Pilih catatan aktivitas ${item.name} ${item.date}`}
                      checked={selection.selected.has(`log:${item.id}`)}
                      onChange={(event) =>
                        selection.toggle(
                          `log:${item.id}`,
                          event.currentTarget.checked,
                        )
                      }
                      className="mr-2 accent-slate-700"
                    />
                    {item.date}
                  </td>
                  <td className="p-3">{item.name}</td>
                  <td className="p-3">
                    {item.workCenter || 'Tanpa work center'}
                  </td>
                  <td className="p-3 tabular-nums">
                    {number.format(item.durationSec)}
                  </td>
                  <td className="p-3 tabular-nums">
                    {item.employeeNames?.length ?? 0}
                  </td>
                  <td className="p-3">
                    {item.employeeNames?.join(', ') || '—'}
                  </td>
                </tr>
              ))}
              {!logs.data?.length && (
                <tr>
                  <td colSpan={6} className="p-6 text-center text-slate-500">
                    {logs.isPending
                      ? 'Memuat catatan…'
                      : 'Belum ada catatan aktivitas.'}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        ) : (
          <table className="w-full min-w-max text-left text-xs">
            <thead className="bg-slate-100 text-slate-700">
              <tr>
                <SortableTableHeaders
                  columns={standardColumns}
                  sort={standardSort.sort}
                  onSort={standardSort.toggle}
                  className="p-2"
                />
                <th scope="col" className="p-3">
                  Aksi
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {standardPage.rows.map((item) => (
                <tr
                  key={item.id}
                  {...activityActions({ kind: 'standard', value: item })}
                >
                  <td className="p-3">
                    <input
                      type="checkbox"
                      aria-label={`Pilih master aktivitas ${item.name}`}
                      checked={selection.selected.has(`standard:${item.id}`)}
                      onChange={(event) =>
                        selection.toggle(
                          `standard:${item.id}`,
                          event.currentTarget.checked,
                        )
                      }
                      className="mr-2 accent-slate-700"
                    />
                    {item.name}
                  </td>
                  <td className="p-3">
                    {item.workCenter || 'Semua Work Center'}
                  </td>
                  <td className="p-3 tabular-nums">
                    {number.format(item.durationSec)}
                  </td>
                  <td className="p-3 tabular-nums">{item.mp}</td>
                  <td className="p-3">
                    <button
                      type="button"
                      className="text-blue-700 hover:underline"
                      onClick={() => open({ kind: 'standard', value: item })}
                    >
                      Edit
                    </button>
                  </td>
                </tr>
              ))}
              {!standards.data?.length && (
                <tr>
                  <td colSpan={5} className="p-6 text-center text-slate-500">
                    {standards.isPending
                      ? 'Memuat master…'
                      : 'Belum ada master aktivitas.'}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        )}
      </section>
      {currentPage.pagination.totalItems > 0 && (
        <PaginationBar language="id" {...currentPage.pagination} />
      )}
      {actions.menu}
      <BulkDeleteDialog
        open={bulkDeleteOpen}
        count={selection.selected.size}
        label="data aktivitas"
        pending={bulkDeletePending}
        error={bulkDeleteError}
        onClose={() => setBulkDeleteOpen(false)}
        onConfirm={() => void deleteSelectedRows()}
      />
      <Modal
        open={!!editor}
        onClose={() => {
          if (!busy) setEditor(undefined)
        }}
        title={
          (editor?.value ? 'Edit ' : 'Tambah ') +
          (editor?.kind === 'standard'
            ? 'Master Aktivitas'
            : 'Catatan Aktivitas')
        }
      >
        {editor && (
          <form onSubmit={save} className="space-y-3">
            {error && (
              <p
                role="alert"
                className="rounded-md bg-red-50 p-2 text-xs text-red-800"
              >
                {error}
              </p>
            )}
            {editor.kind === 'standard' ? (
              <>
                <label className="block text-xs font-medium">
                  Nama aktivitas
                  <input
                    name="name"
                    className={field}
                    defaultValue={editor.value?.name}
                    required
                  />
                </label>
                <label className="block text-xs font-medium">
                  Work Center (opsional)
                  <select
                    className={field}
                    value={center}
                    onChange={(event) => setCenter(event.target.value)}
                  >
                    <option value="">Semua Work Center</option>
                    {activeCenters.map((item) => (
                      <option key={item.id} value={item.workCenter}>
                        {item.workCenter}
                      </option>
                    ))}
                  </select>
                </label>
                <label className="block text-xs font-medium">
                  Waktu (s) per kejadian
                  <input
                    name="durationSec"
                    type="number"
                    min="0.01"
                    step="any"
                    className={field}
                    defaultValue={editor.value?.durationSec}
                    required
                  />
                </label>
                <label className="block text-xs font-medium">
                  MP standar
                  <input
                    name="mp"
                    type="number"
                    min="1"
                    step="1"
                    className={field}
                    defaultValue={editor.value?.mp}
                    required
                  />
                </label>
              </>
            ) : (
              <>
                <label className="block text-xs font-medium">
                  Tanggal aktivitas
                  <input
                    name="date"
                    type="date"
                    className={field}
                    value={activityDate}
                    onChange={(event) => setActivityDate(event.target.value)}
                    required
                  />
                </label>
                <label className="block text-xs font-medium">
                  Work Center (opsional)
                  <select
                    className={field}
                    value={center}
                    onChange={(event) => {
                      const value = event.target.value
                      setCenter(value)
                      setMode(
                        /^(73|79)$/.test(centerNumber(value)) ? '' : 'packing',
                      )
                      setRawAxId(undefined)
                      setOrderSearch('')
                    }}
                  >
                    <option value="">Tanpa Work Center</option>
                    {activeCenters.map((item) => (
                      <option key={item.id} value={item.workCenter}>
                        {item.workCenter}
                      </option>
                    ))}
                  </select>
                </label>
                {dual && (
                  <label className="block text-xs font-medium">
                    Mode
                    <select
                      className={field}
                      value={mode}
                      required
                      onChange={(event) =>
                        setMode(event.target.value as typeof mode)
                      }
                    >
                      <option value="">Pilih mode penggunaan</option>
                      <option value="packing">Packing</option>
                      <option value="proses">Proses</option>
                    </select>
                  </label>
                )}
                <label className="block text-xs font-medium">
                  Aktivitas
                  <select
                    className={field}
                    value={standardId || ''}
                    required
                    onChange={(event) =>
                      (() => {
                        const nextId = Number(event.target.value)
                        setStandardId(nextId)
                        const standard = (standards.data ?? []).find(
                          (item) => item.id === nextId,
                        )
                        if (standard?.workCenter) {
                          setCenter(standard.workCenter)
                          setMode(
                            /^(73|79)$/.test(centerNumber(standard.workCenter))
                              ? ''
                              : 'packing',
                          )
                        }
                      })()
                    }
                  >
                    <option value="">Pilih master aktivitas</option>
                    {(standards.data ?? []).map((item) => (
                      <option key={item.id} value={item.id}>
                        {item.name}
                      </option>
                    ))}
                  </select>
                </label>
                <label className="block text-xs font-medium">
                  Jumlah kejadian
                  <input
                    type="number"
                    min="1"
                    step="1"
                    className={field}
                    value={occurrences}
                    onChange={(event) => setOccurrences(event.target.value)}
                    required
                  />
                </label>
                <div>
                  <label
                    htmlFor="activity-mp-search"
                    className="block text-xs font-medium text-slate-700"
                  >
                    Nama MP (catatan, opsional)
                  </label>
                  <p className="mt-1 text-[11px] text-slate-500">
                    Hanya untuk catatan aktivitas; tidak menambah Working Hours
                    atau WHE. MP yang sudah tercatat pada order tanggal ini
                    muncul lebih dulu.
                  </p>
                  <ReferenceInput
                    id="activity-mp-search"
                    label="Cari nama MP"
                    value={employeeSearch}
                    references={activityEmployeeReferences}
                    isLoading={employees.isLoading || orders.isLoading}
                    onChange={setEmployeeSearch}
                    onSelect={(name) => {
                      setActivityEmployeeNames((current) =>
                        current.includes(name) ? current : [...current, name],
                      )
                      setEmployeeSearch('')
                    }}
                  />
                  {activityEmployeeNames.length > 0 && (
                    <div className="mt-2 flex flex-wrap gap-1.5">
                      {activityEmployeeNames.map((name) => (
                        <button
                          key={name}
                          type="button"
                          className="rounded-full bg-slate-100 px-2.5 py-1 text-xs text-slate-700 hover:bg-slate-200"
                          onClick={() =>
                            setActivityEmployeeNames((current) =>
                              current.filter((item) => item !== name),
                            )
                          }
                          aria-label={`Hapus nama MP ${name}`}
                        >
                          {name} ×
                        </button>
                      ))}
                    </div>
                  )}
                </div>
                {center && (
                  <ReferenceInput
                    label="Cari Production Order (opsional)"
                    value={orderSearch}
                    references={orderReferences}
                    isLoading={orders.isLoading}
                    onChange={(value) => {
                      setOrderSearch(value)
                      setRawAxId(undefined)
                    }}
                    onSelect={(value) =>
                      setRawAxId(
                        orderReferences.find((order) => order.value === value)
                          ?.id,
                      )
                    }
                  />
                )}
                {estimate !== null && (
                  <p className="rounded bg-slate-100 p-2 text-xs text-slate-700">
                    {number.format(estimate)} jam-orang aktivitas · Waktu (s){' '}
                    {chosen?.durationSec} × MP standar {chosen?.mp} ×{' '}
                    {occurrences} kejadian ÷ 3.600
                  </p>
                )}
              </>
            )}
            {editor.value && (
              <DeleteConfirmation
                defaultOpen={confirmDelete}
                label="Hapus"
                description={
                  editor.kind === 'standard'
                    ? 'Hapus master aktivitas ini?'
                    : 'Hapus catatan aktivitas ini dari perhitungan loading?'
                }
                pending={busy}
                onDelete={() => {
                  if (!editor.value) return
                  setError('')
                  remove.mutate({
                    type:
                      editor.kind === 'log'
                        ? 'activities'
                        : 'activities/standards',
                    id: editor.value.id,
                  })
                }}
              />
            )}
            <div className="flex justify-end">
              <button type="submit" className={submit} disabled={busy}>
                Simpan
              </button>
            </div>
          </form>
        )}
      </Modal>
    </div>
  )
}
