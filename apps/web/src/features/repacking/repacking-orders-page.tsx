import { SortableTableHeaders } from '../../components/ui/sortable-table-headers'
import { type SortColumn, useTableSort } from '../../hooks/use-table-sort'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { AlertTriangle, Edit3 } from 'lucide-react'
import { type FormEvent, useEffect, useMemo, useRef, useState } from 'react'
import { PaginationBar } from '../../components/ui/pagination-bar'
import {
  selectionMenuActions,
  useTableActionMenu,
} from '../../components/ui/table-action-menu'
import { useTablePage } from '../../hooks/use-table-page'
import { useTableSelection } from '../../hooks/use-table-selection'
import { DeleteConfirmation } from '../../components/ui/delete-confirmation'
import { ReferenceInput } from '../../components/ui/reference-input'
import { useDebouncedValue } from '../../hooks/use-debounced-value'
import { referenceKey } from '../../lib/reference-search'
import { TableFilterBar } from '../../components/ui/table-filter-bar'
import { Modal } from '../../components/ui/modal'
import { ErrorBanner } from '../../components/ui/query-states'
import { useToast } from '../../components/ui/toast'
import {
  createRepackingOrder,
  deleteRepackingRecord,
  fetchEmployees,
  fetchRepackingOrders,
  fetchRepackingDashboard,
  updateRepackingOrder,
} from './api'
import { RepackingOrderMasterPanel } from './repacking-order-master-panel'
import {
  computeRepackingPreview,
  effectiveCycleTime,
  packingQuantityVariance,
  type RepackingOrderView,
} from './types'

type OrderTab = 'detail' | 'actual' | 'master'

interface EditorState {
  row: RepackingOrderView
  employeeId: string
  employeeIds: string[]
  workHoursPerPerson: string
  aktualQtyKemasan: string
  actualWeightKg: string
}

const orderDateFormatter = new Intl.DateTimeFormat('id-ID', {
  day: '2-digit',
  month: 'short',
  year: 'numeric',
  timeZone: 'UTC',
})

function formatOrderDate(value?: string) {
  if (!value) return '—'
  const date = new Date(`${value.slice(0, 10)}T00:00:00Z`)
  return Number.isNaN(date.getTime()) ? value : orderDateFormatter.format(date)
}

export function RepackingOrdersPage({
  canManage = false,
}: {
  canManage?: boolean
} = {}) {
  const actions = useTableActionMenu()
  const [orderToRemove, setOrderToRemove] = useState<RepackingOrderView | null>(
    null,
  )
  const [search, setSearch] = useState('')
  const [workCenter, setWorkCenter] = useState('')
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [status, setStatus] = useState('')
  const orderSelection = useTableSelection<number>(
    JSON.stringify([search, workCenter, from, to, status]),
  )
  const selectedOrderIds = orderSelection.selected
  const [addOpen, setAddOpen] = useState(false)
  const [addSearch, setAddSearch] = useState('')
  const [confirmBulkReset, setConfirmBulkReset] = useState(false)
  const [confirmBulkDelete, setConfirmBulkDelete] = useState(false)
  const [highlightedOrderId, setHighlightedOrderId] = useState<number | null>(
    null,
  )
  const highlightTimer = useRef<number | undefined>(undefined)
  useEffect(
    () => () => {
      if (highlightTimer.current !== undefined)
        window.clearTimeout(highlightTimer.current)
    },
    [],
  )
  const [confirmDelete, setConfirmDelete] = useState(false)
  const queryClient = useQueryClient()
  const toast = useToast()
  const centerDashboard = useQuery({
    queryKey: ['repacking', 'dashboard', 'orders', workCenter, from, to],
    queryFn: () => fetchRepackingDashboard(true, { from, to }, workCenter),
    enabled: !!workCenter,
  })
  const centerDays = new Map(
    centerDashboard.data?.daily.map((day) => [day.date, day]),
  )
  const dayForOrder = (order: RepackingOrderView) =>
    workCenter
      ? centerDays.get(order.scheduleDate ?? '')
      : order.extendedDailyMetrics
  const [empSearch, setEmpSearch] = useState('')
  const [editor, setEditor] = useState<EditorState | null>(null)
  const [activeTab, setActiveTab] = useState<OrderTab>('actual')
  const [confirmVariance, setConfirmVariance] = useState(false)
  const [formError, setFormError] = useState<string | null>(null)

  const ordersQuery = useQuery({
    queryKey: ['repacking', 'orders'],
    queryFn: fetchRepackingOrders,
  })
  const employeesQuery = useQuery({
    queryKey: ['repacking', 'masters', 'employees'],
    queryFn: fetchEmployees,
  })

  const originalOrder = editor?.row
  const activeOrder = originalOrder
    ? (ordersQuery.data?.find((order) =>
        originalOrder.entryId
          ? order.entryId === originalOrder.entryId
          : order.rawAxId === originalOrder.rawAxId,
      ) ?? originalOrder)
    : undefined
  const missingRequiredMaster = activeOrder?.missingMasters.some(
    (key) =>
      key === 'MISSING_WORK_CENTER' || key === 'MISSING_MASTER_CYCLETIME',
  )
  const activeDay = activeOrder ? dayForOrder(activeOrder) : undefined
  const employeeNames = useMemo(
    () =>
      new Map(
        employeesQuery.data?.map((employee) => [employee.id, employee.name]),
      ),
    [employeesQuery.data],
  )

  function crewNames(order: RepackingOrderView) {
    const ids = new Set(
      [...(order.employeeIds ?? []), order.employeeId].filter(Boolean),
    )
    return Array.from(
      ids,
      (id) =>
        employeeNames.get(id) ??
        (id === order.employeeId && order.employeeName
          ? order.employeeName
          : id),
    )
  }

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

  const deleteMutation = useMutation({
    mutationFn: deleteRepackingRecord,
    onSuccess: () => {
      toast.success('Aktual Repacking sudah direset')
      setEditor(null)
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
    onError: (error) => setFormError(error.message),
  })

  const removeOrder = useMutation({
    mutationFn: (id: number) =>
      deleteRepackingRecord({ type: 'source-orders', id }),
    onSuccess: (_data, id) => {
      toast.success('Order Repacking dihapus')
      setOrderToRemove(null)
      orderSelection.toggle(id, false)
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
  })

  const removeSelectedOrders = useMutation({
    mutationFn: async (ids: number[]) => {
      const deleted: number[] = []
      const failed: number[] = []
      for (let start = 0; start < ids.length; start += 8) {
        const batch = ids.slice(start, start + 8)
        const results = await Promise.allSettled(
          batch.map((id) =>
            deleteRepackingRecord({ type: 'source-orders', id }),
          ),
        )
        results.forEach((result, index) => {
          const id = batch[index]
          if (id === undefined) return
          if (result.status === 'fulfilled') deleted.push(id)
          else failed.push(id)
        })
      }
      return { deleted, failed }
    },
    onSuccess: ({ deleted, failed }) => {
      setConfirmBulkDelete(false)
      orderSelection.replace(failed)
      if (deleted.length) toast.success(`${deleted.length} order dihapus`)
      if (failed.length)
        toast.error(`${failed.length} order gagal dihapus; coba lagi.`)
      void queryClient.invalidateQueries({ queryKey: ['repacking'] })
    },
  })

  function confirmOrderRemoval(row: RepackingOrderView) {
    removeOrder.reset()
    setOrderToRemove(row)
  }

  const scopedOrders = useMemo(
    () =>
      (ordersQuery.data ?? []).filter((item) => {
        return item.machineType === 'packing'
      }),
    [ordersQuery.data],
  )
  const queryKey = useDebouncedValue(referenceKey(search))
  const orderReferences = useMemo(
    () =>
      scopedOrders.map((order) => ({
        value: order.itemNumber || order.production,
        subtitle: order.itemName,
        badge: order.workCenter,
      })),
    [scopedOrders],
  )
  const workCenters = Array.from(
    new Set(scopedOrders.map((order) => order.workCenter)),
  ).sort()
  const incomplete = (order: RepackingOrderView) =>
    !order.entryId ||
    order.aktualQtyKemasan === undefined ||
    crewNames(order).length === 0
  const filteredOrders = scopedOrders.filter(
    (order) =>
      (!workCenter || order.workCenter === workCenter) &&
      (!from || (!!order.scheduleDate && order.scheduleDate >= from)) &&
      (!to || (!!order.scheduleDate && order.scheduleDate <= to)) &&
      (!status ||
        (status === 'actual' ? !incomplete(order) : incomplete(order))) &&
      (!queryKey ||
        [
          order.production,
          order.itemNumber,
          order.itemName,
          order.workCenter,
          ...crewNames(order),
        ].some((value) => referenceKey(value).includes(queryKey))),
  )
  const orderColumns: SortColumn<RepackingOrderView>[] = [
    { label: 'Tanggal', value: (row) => row.scheduleDate },
    { label: 'PO Number', value: (row) => row.production },
    { label: 'Item Number', value: (row) => row.itemNumber },
    { label: 'Item Packing', value: (row) => row.itemName },
    { label: 'Work Center', value: (row) => row.workCenter },
    { label: 'Qty', value: (row) => row.quantity, numeric: true },
    {
      label: 'CT Standard (s)',
      value: (row) => (row.cycleTimeSec > 0 ? row.cycleTimeSec : undefined),
      numeric: true,
    },
    {
      label: 'CT Aktual (s)',
      title:
        'Estimasi waktu kru aktual untuk menyelesaikan jumlah produk dalam satu siklus standar',
      numeric: true,
      value: (row) => {
        const count = crewNames(row).length
        if (count && !row.missingMasters?.length) {
          return (
            row.metrics?.effectiveCycleTimeSec ??
            effectiveCycleTime(row.cycleTimeSec, row.manPower, count)
          )
        }
      },
    },
    {
      label: 'MP',
      value: (row) => crewNames(row).length || undefined,
      numeric: true,
    },
    {
      label: 'Loading Hours',
      numeric: true,
      value: (row) =>
        !row.missingMasters?.length && row.cycleTimeSec > 0 && row.manPower > 0
          ? (row.cycleTimeSec * row.manPower * row.quantity) / 3600
          : undefined,
    },
    {
      label: 'Working Hours',
      value: (row) => dayForOrder(row)?.workingHours || undefined,
      numeric: true,
    },
    {
      label: 'WHE (%)',
      numeric: true,
      value: (row) => {
        const day = dayForOrder(row)
        return day && day.workingHours > 0 ? day.whePercent : undefined
      },
    },
    { label: 'Nama MP', value: (row) => crewNames(row).join(', ') },
    {
      label: 'Berat/Kms (Kg)',
      value: (row) =>
        row.beratPerKemasan > 0 ? row.beratPerKemasan : undefined,
      numeric: true,
    },
    {
      label: 'Aktual Qty',
      value: (row) => row.aktualQtyKemasan,
      numeric: true,
    },
    {
      label: 'Plan (Kg)',
      value: (row) =>
        row.beratPerKemasan > 0
          ? row.beratPerKemasan * row.quantity
          : undefined,
      numeric: true,
    },
    {
      label: 'Aktual (Kg)',
      value: (row) => row.actualWeightKg ?? row.metrics?.aktualBeratKg,
      numeric: true,
    },
    {
      label: 'Loss/Kms (Kg)',
      title: 'Loss Packing (Kg) dibagi Qty ERP',
      value: (row) =>
        row.metrics && row.quantity > 0
          ? row.metrics.lossPacking / row.quantity
          : undefined,
      numeric: true,
    },
    {
      label: 'Loss Packing (Kg)',
      value: (row) => row.metrics?.lossPacking,
      numeric: true,
    },
  ]
  const orderSort = useTableSort(filteredOrders, orderColumns)
  const orderPage = useTablePage(
    orderSort.rows,
    JSON.stringify([queryKey, workCenter, from, to, status, orderSort.key]),
  )
  const incompleteOrders = filteredOrders.filter(incomplete).length
  const addCandidates = scopedOrders.filter(
    (order) => order.rawAxId !== undefined && !order.entryId,
  )
  const selectedActuals = scopedOrders.filter(
    (order) =>
      order.rawAxId !== undefined &&
      selectedOrderIds.has(order.rawAxId) &&
      order.entryId,
  )
  const resetSelected = useMutation({
    mutationFn: async (orders: RepackingOrderView[]) => {
      const results = await Promise.allSettled(
        orders.map((order) =>
          deleteRepackingRecord({ type: 'orders', id: order.entryId ?? '' }),
        ),
      )
      const failed = orders.flatMap((order, index) =>
        results[index]?.status === 'rejected' && order.rawAxId !== undefined
          ? [order.rawAxId]
          : [],
      )
      orderSelection.replace(failed)
      await queryClient.invalidateQueries({ queryKey: ['repacking'] })
      if (failed.length)
        throw new Error(
          `${orders.length - failed.length} aktual direset, ${failed.length} gagal.`,
        )
      setConfirmBulkReset(false)
      toast.success(`${orders.length} aktual direset`)
    },
  })

  const selectableIds = filteredOrders.flatMap((order) =>
    order.rawAxId === undefined ? [] : [order.rawAxId],
  )
  const allFilteredSelected = orderSelection.allSelected(selectableIds)

  function selectFilteredOrders(checked: boolean) {
    orderSelection.toggleAll(selectableIds, checked)
  }

  const pageOrderIds = orderPage.rows.flatMap((order) =>
    order.rawAxId === undefined ? [] : [order.rawAxId],
  )
  const orderSelectionActions = canManage
    ? selectionMenuActions({
        canSelectAll: selectableIds.length > 0 && !allFilteredSelected,
        selectAll: () => selectFilteredOrders(true),
        selectPage:
          pageOrderIds.length && !orderSelection.allSelected(pageOrderIds)
            ? () => orderSelection.toggleAll(pageOrderIds, true)
            : undefined,
        invertPage: pageOrderIds.length
          ? () => orderSelection.invert(pageOrderIds)
          : undefined,
        clear: selectedOrderIds.size ? orderSelection.clear : undefined,
        remove: selectedOrderIds.size
          ? () => {
              removeSelectedOrders.reset()
              setConfirmBulkDelete(true)
            }
          : undefined,
        reset: selectedActuals.length
          ? () => {
              resetSelected.reset()
              setConfirmBulkReset(true)
            }
          : undefined,
      })
    : []

  const employeeReferences = useMemo(
    () =>
      (employeesQuery.data ?? [])
        .filter(
          (employee) =>
            employee.status === 'active' &&
            !editor?.employeeIds.includes(employee.id),
        )
        .map((employee) => ({
          value: employee.id,
          subtitle: employee.name,
          searchText: employee.position,
        })),
    [employeesQuery.data, editor?.employeeIds],
  )

  const livePreview = useMemo(() => {
    if (!editor || !activeOrder) return null
    const { quantity, cycleTimeSec, manPower, beratPerKemasan } = activeOrder
    const empCount = editor.employeeIds.length
    const wh = Number(editor.workHoursPerPerson) || 8
    const aktual = Number(editor.aktualQtyKemasan) || 0
    return computeRepackingPreview({
      quantity,
      cycleTimeSec,
      manPower,
      actualEmployeeCount: empCount,
      workHoursPerPerson: wh,
      beratPerKemasan,
      aktualQtyKemasan: aktual,
      actualWeightKg: editor.actualWeightKg.trim()
        ? Number(editor.actualWeightKg)
        : undefined,
    })
  }, [editor, activeOrder])

  function openRowEditor(
    row: RepackingOrderView,
    tab: OrderTab = 'actual',
    deleting = false,
  ) {
    setConfirmDelete(deleting)
    setActiveTab(canManage ? tab : 'detail')
    setFormError(null)
    setEmpSearch('')
    setConfirmVariance(false)
    const fallbackEmp = row.employeeId
    const initialIds =
      row.employeeIds && row.employeeIds.length > 0
        ? row.employeeIds
        : fallbackEmp
          ? [fallbackEmp]
          : []
    setEditor({
      row,
      employeeId: fallbackEmp,
      employeeIds: initialIds,
      workHoursPerPerson: String(
        row.workHoursPerPerson > 0 ? row.workHoursPerPerson : 8,
      ),
      actualWeightKg: row.actualWeightKg?.toString() ?? '',
      aktualQtyKemasan:
        row.aktualQtyKemasan !== undefined ? String(row.aktualQtyKemasan) : '',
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
    })
  }

  function handleSave(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    saveActual(false)
  }

  function saveActual(confirmed: boolean) {
    if (!editor || !activeOrder) return
    setFormError(null)

    const wh = editor.workHoursPerPerson.trim()
      ? Number(editor.workHoursPerPerson)
      : 8
    const aktual = editor.aktualQtyKemasan.trim()
      ? Number(editor.aktualQtyKemasan)
      : undefined
    const measured = editor.actualWeightKg.trim()
      ? Number(editor.actualWeightKg)
      : undefined
    if (
      measured !== undefined &&
      (!Number.isFinite(measured) ||
        measured < 0 ||
        aktual === undefined ||
        (aktual === 0 && measured > 0))
    ) {
      setFormError(
        'Isi kuantitas kemasan yang sesuai dengan berat timbang aktual.',
      )
      return
    }
    if (!editor.employeeId) {
      setFormError('Minimal 1 MP wajib dipilih.')
      return
    }
    if (aktual !== undefined && (!Number.isFinite(aktual) || aktual < 0)) {
      setFormError('Aktual Qty harus 0 atau lebih.')
      return
    }
    if (!Number.isFinite(wh) || wh <= 0) {
      setFormError('Jam kerja per orang harus lebih dari 0.')
      return
    }

    if (aktual !== undefined && !confirmed) {
      const plannedKg = activeOrder.quantity * activeOrder.beratPerKemasan
      const variance = packingQuantityVariance(
        plannedKg,
        measured ?? aktual * activeOrder.beratPerKemasan,
      )
      if (
        packingQuantityVariance(activeOrder.quantity, aktual) < 0 ||
        variance < 0 ||
        (plannedKg > 0 && variance / plannedKg >= 0.1)
      ) {
        setConfirmVariance(true)
        return
      }
    }
    setConfirmVariance(false)

    const values = {
      employeeId: editor.employeeId,
      employeeIds: editor.employeeIds,
      workHoursPerPerson: wh,
      aktualQtyKemasan: aktual,
      actualWeightKg: measured,
      confirmWeightVariance: confirmed || undefined,
    }
    if (editor.row.entryId) {
      updateMutation.mutate({
        id: editor.row.entryId,
        payload: {
          ...values,
          clearAktualQtyKemasan: aktual === undefined,
          clearActualWeightKg: measured === undefined || undefined,
        },
      })
    } else if (editor.row.rawAxId !== undefined) {
      createMutation.mutate({ rawAxId: editor.row.rawAxId, ...values })
    }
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
      </div>

      <TableFilterBar
        add={
          canManage
            ? {
                label: 'Tambah aktual',
                run: () => {
                  setAddSearch('')
                  setAddOpen(true)
                },
              }
            : undefined
        }
        selection={
          canManage
            ? {
                selectedCount: selectedOrderIds.size,
                totalCount: selectableIds.length,
                allSelected: allFilteredSelected,
                onToggleAll: selectFilteredOrders,
                actions: orderSelectionActions,
                onClear: orderSelection.clear,
                onDelete: () => {
                  removeSelectedOrders.reset()
                  setConfirmBulkDelete(true)
                },
              }
            : undefined
        }
      >
        <div className="min-w-64 flex-1">
          <ReferenceInput
            type="search"
            label="Cari Production Order, Item, atau Work Center"
            value={search}
            references={orderReferences}
            onChange={setSearch}
            isLoading={ordersQuery.isLoading}
          />
        </div>
        <label className="grid gap-1">
          Tanggal mulai
          <input
            type="date"
            value={from}
            max={to || undefined}
            onChange={(e) => setFrom(e.target.value)}
            className="rounded border border-slate-200 px-2 py-1.5"
          />
        </label>
        <label className="grid gap-1">
          Tanggal akhir
          <input
            type="date"
            value={to}
            min={from || undefined}
            onChange={(e) => setTo(e.target.value)}
            className="rounded border border-slate-200 px-2 py-1.5"
          />
        </label>
        <label className="grid gap-1">
          Work Center
          <select
            value={workCenter}
            onChange={(e) => setWorkCenter(e.target.value)}
            className="rounded border border-slate-200 px-2 py-1.5"
          >
            <option value="">Semua Work Center</option>
            {workCenters.map((center) => (
              <option key={center}>{center}</option>
            ))}
          </select>
        </label>
        <label className="grid gap-1">
          Status aktual
          <select
            value={status}
            onChange={(e) => setStatus(e.target.value)}
            className="rounded border border-slate-200 px-2 py-1.5"
          >
            <option value="">Semua status</option>
            <option value="actual">Sudah diisi</option>
            <option value="pending">Belum diisi</option>
          </select>
        </label>
        <button
          type="button"
          className="px-2 py-1.5 text-slate-700"
          onClick={() => {
            setFrom('')
            setTo('')
            setWorkCenter('')
            setStatus('')
            setSearch('')
            setHighlightedOrderId(null)
          }}
        >
          Reset filter
        </button>
      </TableFilterBar>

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

      {incompleteOrders > 0 && (
        <p
          role="status"
          className="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-950"
        >
          <button
            type="button"
            title="Tampilkan dan buka daftar order yang belum lengkap"
            className="font-medium underline decoration-amber-500 underline-offset-2 hover:text-amber-800"
            onClick={() => {
              const targetOrder = orderSort.rows.find(incomplete)
              setStatus('pending')
              if (targetOrder?.rawAxId !== undefined) {
                const targetId = targetOrder.rawAxId
                setHighlightedOrderId(targetId)
                window.clearTimeout(highlightTimer.current)
                highlightTimer.current = window.setTimeout(
                  () => setHighlightedOrderId(null),
                  5000,
                )
                window.setTimeout(
                  () =>
                    document
                      .getElementById(`repacking-order-${targetId}`)
                      ?.scrollIntoView({ behavior: 'smooth', block: 'center' }),
                  0,
                )
              } else {
                document
                  .getElementById('repacking-orders-table')
                  ?.scrollIntoView({ behavior: 'smooth', block: 'start' })
              }
            }}
          >
            {incompleteOrders} order belum lengkap. Klik untuk lihat order yang
            perlu dilengkapi.
          </button>
        </p>
      )}

      <div
        id="repacking-orders-table"
        className="scroll-mt-4 rounded-xl border border-slate-200 bg-white overflow-hidden"
      >
        <div
          className="max-h-[68vh] overflow-auto"
          tabIndex={0}
          role="region"
          aria-label="Tabel Repacking Orders"
        >
          <table className="w-full min-w-max border-separate border-spacing-0 text-left text-sm">
            <thead className="sticky top-0 z-20 border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wider text-slate-600">
              <tr>
                {canManage && (
                  <th
                    className="w-10 px-3 py-2.5"
                    {...actions.rowActions<HTMLTableCellElement>(
                      orderSelectionActions,
                    )}
                  >
                    <input
                      type="checkbox"
                      aria-label="Pilih semua order yang sedang difilter"
                      checked={allFilteredSelected}
                      ref={(input) => {
                        if (input)
                          input.indeterminate =
                            !allFilteredSelected && selectedOrderIds.size > 0
                      }}
                      disabled={selectableIds.length === 0}
                      onChange={(event) =>
                        selectFilteredOrders(event.currentTarget.checked)
                      }
                      className="accent-slate-700"
                    />
                  </th>
                )}
                <SortableTableHeaders
                  columns={orderColumns}
                  sort={orderSort.sort}
                  onSort={orderSort.toggle}
                  className="px-2 py-2"
                />
                <th className="px-3 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {filteredOrders.length > 0 ? (
                orderPage.rows.map((row) => {
                  const hasMissing =
                    row.missingMasters && row.missingMasters.length > 0
                  const crew = crewNames(row)
                  const day = dayForOrder(row)
                  const rowActions = [
                    {
                      label: 'Detail order',
                      run: () => openRowEditor(row, 'detail'),
                    },
                    ...(canManage
                      ? [
                          {
                            label: hasMissing
                              ? 'Lengkapi master'
                              : row.entryId
                                ? 'Edit aktual'
                                : 'Tambah aktual',
                            run: () =>
                              openRowEditor(
                                row,
                                hasMissing ? 'master' : 'actual',
                              ),
                          },
                          ...(row.entryId
                            ? [
                                {
                                  label: 'Reset aktual',
                                  danger: true,
                                  run: () => openRowEditor(row, 'actual', true),
                                },
                              ]
                            : []),
                          ...(row.rawAxId !== undefined
                            ? [
                                {
                                  label: 'Hapus order',
                                  danger: true,
                                  run: () => confirmOrderRemoval(row),
                                },
                              ]
                            : []),
                        ]
                      : []),
                  ]
                  return (
                    <tr
                      {...actions.rowActions(
                        selectedOrderIds.size
                          ? orderSelectionActions
                          : [...rowActions, ...orderSelectionActions],
                      )}
                      id={
                        row.rawAxId === undefined
                          ? undefined
                          : `repacking-order-${row.rawAxId}`
                      }
                      key={`${row.rawAxId ?? 'm'}-${row.entryId ?? row.production}`}
                      className={
                        highlightedOrderId === row.rawAxId
                          ? 'animate-pulse bg-amber-200 ring-2 ring-inset ring-amber-500'
                          : 'hover:bg-slate-50/70'
                      }
                    >
                      {canManage && (
                        <td className="px-3 py-2.5">
                          <input
                            type="checkbox"
                            aria-label={`Pilih order ${row.production}`}
                            checked={
                              row.rawAxId !== undefined &&
                              selectedOrderIds.has(row.rawAxId)
                            }
                            disabled={row.rawAxId === undefined}
                            onChange={(event) => {
                              if (row.rawAxId === undefined) return
                              const id = row.rawAxId
                              const checked = event.currentTarget.checked
                              orderSelection.toggle(id, checked)
                            }}
                            className="accent-slate-700"
                          />
                        </td>
                      )}
                      <td className="whitespace-nowrap px-3 py-2.5 font-medium">
                        {formatOrderDate(row.scheduleDate)}
                      </td>
                      <td className="px-3 py-2.5 font-mono font-medium text-slate-900">
                        {row.production}
                      </td>
                      <td className="whitespace-nowrap px-3 py-2.5 font-mono">
                        {row.itemNumber || '—'}
                      </td>
                      <td className="min-w-56 max-w-80 whitespace-normal px-3 py-2.5 font-medium text-slate-900">
                        {row.itemName || '—'}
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
                        {crew.length && !hasMissing
                          ? (
                              row.metrics?.effectiveCycleTimeSec ??
                              effectiveCycleTime(
                                row.cycleTimeSec,
                                row.manPower,
                                crew.length,
                              )
                            ).toFixed(2)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {crew.length || '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {!hasMissing && row.cycleTimeSec > 0 && row.manPower > 0
                          ? (
                              (row.cycleTimeSec * row.manPower * row.quantity) /
                              3600
                            ).toFixed(2)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {day && day.workingHours > 0
                          ? day.workingHours.toFixed(2)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {day && day.workingHours > 0
                          ? day.whePercent.toFixed(2) + '%'
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5">
                        {crew.length > 0 ? (
                          <ul className="min-w-32 max-w-56 space-y-1 whitespace-normal text-slate-700">
                            {crew.map((name, index) => (
                              <li key={name + '/' + index}>{name}</li>
                            ))}
                          </ul>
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
                        {row.beratPerKemasan > 0
                          ? (row.beratPerKemasan * row.quantity).toFixed(1)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.actualWeightKg !== undefined
                          ? row.actualWeightKg.toFixed(1)
                          : row.metrics
                            ? row.metrics.aktualBeratKg.toFixed(1)
                            : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.metrics && row.quantity > 0
                          ? (row.metrics.lossPacking / row.quantity).toFixed(2)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right tabular-nums">
                        {row.metrics ? row.metrics.lossPacking.toFixed(2) : '–'}
                      </td>
                      <td className="px-3 py-2.5 text-right">
                        {!canManage ? (
                          <button
                            type="button"
                            className="text-blue-700 hover:underline"
                            onClick={() => openRowEditor(row, 'detail')}
                          >
                            Detail
                          </button>
                        ) : hasMissing ? (
                          <div className="inline-flex items-center gap-1.5">
                            <span
                              title={row.missingMasters.join(', ')}
                              className="inline-flex items-center gap-1 rounded bg-amber-100 px-2 py-0.5 text-[10px] font-medium text-amber-800"
                            >
                              <AlertTriangle className="h-3 w-3" />
                              Master Kosong
                            </span>
                            <button
                              type="button"
                              onClick={() => openRowEditor(row, 'master')}
                              className="rounded border border-amber-300 bg-white px-2 py-0.5 text-[11px] font-medium text-amber-900 hover:bg-amber-50"
                            >
                              Lengkapi
                            </button>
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
                        {canManage && row.rawAxId !== undefined && (
                          <button
                            type="button"
                            className="ml-1 rounded px-2 py-1 text-xs text-red-700 hover:bg-red-50"
                            onClick={() => confirmOrderRemoval(row)}
                          >
                            Hapus order
                          </button>
                        )}
                      </td>
                    </tr>
                  )
                })
              ) : (
                <tr>
                  <td
                    colSpan={canManage ? 21 : 20}
                    className="px-4 py-10 text-center text-slate-500"
                  >
                    Belum ada order ERP pada Work Center Packing aktif.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      {orderPage.pagination.totalItems > 0 && (
        <PaginationBar language="id" {...orderPage.pagination} />
      )}
      {actions.menu}
      <Modal
        open={addOpen}
        title="Tambah aktual"
        onClose={() => setAddOpen(false)}
      >
        {addCandidates.length ? (
          <ReferenceInput
            label="Pilih Production Order"
            value={addSearch}
            onChange={setAddSearch}
            showAllOnFocus
            references={addCandidates.map((order) => ({
              value: String(order.rawAxId),
              label: order.production,
              subtitle: order.itemName,
              badge: order.workCenter,
            }))}
            onSelect={(id) => {
              const order = addCandidates.find(
                (candidate) => String(candidate.rawAxId) === id,
              )
              if (!order) return
              setAddOpen(false)
              openRowEditor(
                order,
                order.missingMasters?.length ? 'master' : 'actual',
              )
            }}
          />
        ) : (
          <p className="text-sm text-slate-600">
            Tidak ada Production Order Packing yang belum punya catatan aktual.
          </p>
        )}
      </Modal>
      <Modal
        open={confirmBulkReset}
        title={`Reset aktual untuk ${selectedActuals.length} order?`}
        onClose={() => {
          if (!resetSelected.isPending) setConfirmBulkReset(false)
        }}
      >
        <p className="text-sm text-slate-700">
          Catatan aktual terpilih akan dikosongkan. Order tetap tampil di daftar
          Repacking.
        </p>
        {resetSelected.error && (
          <p role="alert" className="mt-2 text-xs text-red-700">
            {resetSelected.error.message}
          </p>
        )}
        <div className="mt-4 flex justify-end gap-2">
          <button
            type="button"
            className="rounded border px-3 py-2 text-xs"
            disabled={resetSelected.isPending}
            onClick={() => setConfirmBulkReset(false)}
          >
            Batal
          </button>
          <button
            type="button"
            className="rounded bg-red-700 px-3 py-2 text-xs text-white disabled:opacity-50"
            disabled={resetSelected.isPending || selectedActuals.length === 0}
            onClick={() => resetSelected.mutate(selectedActuals)}
          >
            {resetSelected.isPending ? 'Mereset…' : 'Ya, reset aktual'}
          </button>
        </div>
      </Modal>
      <Modal
        open={confirmBulkDelete}
        title={`Hapus ${selectedOrderIds.size} order Repacking?`}
        onClose={() => {
          if (!removeSelectedOrders.isPending) setConfirmBulkDelete(false)
        }}
      >
        <p className="text-sm text-slate-700">
          Order terpilih akan dihapus dari daftar Repacking dan dashboard,
          termasuk catatan aktualnya. Data sumber ERP tetap tersimpan.
        </p>
        {removeSelectedOrders.error && (
          <p role="alert" className="mt-2 text-xs text-red-700">
            {removeSelectedOrders.error.message}
          </p>
        )}
        <div className="mt-4 flex justify-end gap-2">
          <button
            type="button"
            className="rounded border px-3 py-2 text-xs"
            disabled={removeSelectedOrders.isPending}
            onClick={() => setConfirmBulkDelete(false)}
          >
            Batal
          </button>
          <button
            type="button"
            className="rounded bg-red-700 px-3 py-2 text-xs text-white disabled:opacity-50"
            disabled={
              removeSelectedOrders.isPending || selectedOrderIds.size === 0
            }
            onClick={() =>
              removeSelectedOrders.mutate(Array.from(selectedOrderIds))
            }
          >
            {removeSelectedOrders.isPending
              ? 'Menghapus…'
              : 'Ya, hapus terpilih'}
          </button>
        </div>
      </Modal>
      <Modal
        open={orderToRemove !== null}
        title="Hapus order Repacking"
        onClose={() => {
          if (!removeOrder.isPending) setOrderToRemove(null)
        }}
      >
        <p className="text-sm text-slate-700">
          Production Order <strong>{orderToRemove?.production}</strong> dan
          catatan aktualnya akan dihapus dari Repacking dan dashboard. Baris
          sumber ERP tetap tersimpan.
        </p>
        {removeOrder.error && (
          <p role="alert" className="mt-2 text-xs text-red-700">
            {removeOrder.error.message}
          </p>
        )}
        <div className="mt-4 flex justify-end gap-2">
          <button
            type="button"
            className="rounded border px-3 py-2 text-xs"
            disabled={removeOrder.isPending}
            onClick={() => setOrderToRemove(null)}
          >
            Batal
          </button>
          <button
            type="button"
            className="rounded bg-red-700 px-3 py-2 text-xs text-white disabled:opacity-50"
            disabled={removeOrder.isPending}
            onClick={() => {
              if (orderToRemove?.rawAxId !== undefined)
                removeOrder.mutate(orderToRemove.rawAxId)
            }}
          >
            {removeOrder.isPending ? 'Menghapus...' : 'Ya, hapus order'}
          </button>
        </div>
      </Modal>

      <Modal
        wide
        open={editor !== null}
        onClose={() => {
          if (confirmVariance) setConfirmVariance(false)
          else if (!deleteMutation.isPending) setEditor(null)
        }}
        description={
          activeOrder
            ? `${activeOrder.production} · ${activeOrder.workCenter}`
            : undefined
        }
        title={
          confirmVariance
            ? 'Konfirmasi selisih berat'
            : editor?.row.entryId
              ? 'Edit Data Repacking'
              : 'Tambah Data Repacking'
        }
      >
        {confirmVariance && livePreview && (
          <div className="space-y-4 py-2 text-sm text-slate-700">
            <p className="rounded-lg bg-amber-50 px-3 py-2 text-amber-950">
              {(livePreview.overPlanningKg ?? 0) > 0
                ? 'Aktual melebihi rencana. Selisih dicatat sebagai kelebihan produksi.'
                : 'Jumlah aktual melebihi rencana atau berat aktual kurang 10% atau lebih. Cek input sebelum menyimpan.'}
            </p>
            <dl className="grid grid-cols-2 gap-2">
              <div>
                <dt>Plan (Kg)</dt>
                <dd>{livePreview.planningKemasanKg.toFixed(2)} kg</dd>
              </div>
              <div>
                <dt>Aktual (Kg)</dt>
                <dd>{livePreview.aktualBeratKg.toFixed(2)} kg</dd>
              </div>
              <div>
                <dt>Loss Packing (Kg)</dt>
                <dd>{livePreview.lossPacking.toFixed(2)} kg</dd>
              </div>
              <div>
                <dt>Kelebihan Produksi (Kg)</dt>
                <dd>{(livePreview.overPlanningKg ?? 0).toFixed(2)} kg</dd>
              </div>
            </dl>
            <div className="flex justify-end gap-2">
              <button
                type="button"
                className="rounded-md border px-3 py-2"
                onClick={() => setConfirmVariance(false)}
              >
                Cek kembali
              </button>
              <button
                type="button"
                className="rounded-md bg-slate-900 px-3 py-2 text-white"
                onClick={() => saveActual(true)}
              >
                Setuju dan simpan
              </button>
            </div>
          </div>
        )}
        {!confirmVariance && activeOrder && (
          <div
            className="mb-4 flex flex-wrap gap-2 border-b border-slate-200 pb-3"
            aria-label="Bagian order"
          >
            {(
              [
                ['detail', 'Detail order'],
                ['actual', 'Input aktual'],
                ['master', 'Master data'],
              ] as const
            )
              .filter(([tab]) => canManage || tab === 'detail')
              .map(([tab, label]) => (
                <button
                  key={tab}
                  type="button"
                  aria-pressed={activeTab === tab}
                  onClick={() => setActiveTab(tab)}
                  className={
                    activeTab === tab
                      ? 'rounded-md bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white'
                      : 'rounded-md px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-100'
                  }
                >
                  {label}
                </button>
              ))}
          </div>
        )}
        {activeOrder && activeTab === 'detail' && (
          <dl className="grid grid-cols-2 gap-4 text-sm sm:grid-cols-3">
            {[
              ['Production Order', activeOrder.production],
              ['Item Packing', activeOrder.itemName || '—'],
              ['Item Number', activeOrder.itemNumber || '—'],
              ['Work Center', activeOrder.workCenter],
              ['Tanggal', formatOrderDate(activeOrder.scheduleDate)],
              ['Qty', activeOrder.quantity],
              ['CT Standard (s)', activeOrder.cycleTimeSec || '—'],
              [
                'CT Aktual (s)',
                activeOrder.cycleTimeSec > 0 &&
                crewNames(activeOrder).length > 0
                  ? effectiveCycleTime(
                      activeOrder.cycleTimeSec,
                      activeOrder.manPower,
                      crewNames(activeOrder).length,
                    ).toFixed(2)
                  : '—',
              ],
              ['MP', crewNames(activeOrder).length || '—'],
              ['Berat/Kms (Kg)', activeOrder.beratPerKemasan || '—'],
              [
                'Plan (Kg)',
                activeOrder.beratPerKemasan > 0
                  ? (
                      activeOrder.quantity * activeOrder.beratPerKemasan
                    ).toFixed(2)
                  : '—',
              ],
              ['Aktual Qty', activeOrder.aktualQtyKemasan ?? 'Belum diisi'],
              [
                'Aktual (Kg)',
                activeOrder.actualWeightKg?.toFixed(2) ??
                  activeOrder.metrics?.aktualBeratKg.toFixed(2) ??
                  'Belum diisi',
              ],
              [
                'Loss/Kms (Kg)',
                activeOrder.metrics && activeOrder.quantity > 0
                  ? (
                      activeOrder.metrics.lossPacking / activeOrder.quantity
                    ).toFixed(2)
                  : '—',
              ],
              [
                'Loss Packing (Kg)',
                activeOrder.metrics?.lossPacking.toFixed(2) ?? '—',
              ],
              ['Nama MP', crewNames(activeOrder).join(', ') || 'Belum diisi'],
              ['Working Hours', activeDay?.workingHours.toFixed(2) ?? '—'],
              [
                'WHE (%)',
                activeDay && activeDay.workingHours > 0
                  ? activeDay.whePercent.toFixed(2) + '%'
                  : '—',
              ],
            ].map(([label, value]) => (
              <div key={label}>
                <dt className="text-xs text-slate-500">{label}</dt>
                <dd className="font-medium">{value}</dd>
              </div>
            ))}
          </dl>
        )}
        {activeOrder && activeTab === 'master' && (
          <RepackingOrderMasterPanel
            order={activeOrder}
            refresh={() =>
              queryClient.invalidateQueries({ queryKey: ['repacking'] })
            }
            openActual={() => setActiveTab('actual')}
          />
        )}
        {!confirmVariance && editor && activeTab === 'actual' && (
          <form onSubmit={handleSave} className="space-y-4">
            {missingRequiredMaster && (
              <p className="rounded-md bg-amber-50 p-3 text-xs text-amber-900">
                Lengkapi Work Center dan CT Standard di tab Master data sebelum
                menyimpan.
              </p>
            )}
            {formError && (
              <div
                role="alert"
                className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-800"
              >
                {formError}
              </div>
            )}

            <div className="space-y-2">
              <label
                htmlFor="rp-emp-search"
                className="block text-xs font-medium text-slate-700"
              >
                Nama MP
              </label>
              <ReferenceInput
                showAllOnFocus
                id="rp-emp-search"
                type="search"
                label="Cari MP (nama atau ID)"
                value={empSearch}
                references={employeeReferences}
                onChange={setEmpSearch}
                onSelect={(id) => {
                  toggleEmployeeSelection(id)
                  setEmpSearch('')
                }}
                isLoading={employeesQuery.isLoading}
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
            </div>

            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
              <div>
                <p className="text-xs font-medium text-slate-700">MP</p>
                <p className="mt-1 text-sm tabular-nums">
                  {editor.employeeIds.length}
                </p>
              </div>
              <div>
                <label
                  htmlFor="rp-wh"
                  className="block text-xs font-medium text-slate-700"
                >
                  Working Hours / MP (jam, default 8)
                </label>
                <input
                  id="rp-wh"
                  type="number"
                  step="any"
                  min="0.1"
                  value={editor.workHoursPerPerson}
                  onChange={(e) =>
                    setEditor({ ...editor, workHoursPerPerson: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
                />
              </div>

              <div>
                <label
                  htmlFor="rp-aktual"
                  className="block text-xs font-medium text-slate-700"
                >
                  Aktual Qty (opsional)
                </label>
                <input
                  id="rp-aktual"
                  type="number"
                  step="any"
                  min="0"
                  value={editor.aktualQtyKemasan}
                  onChange={(e) =>
                    setEditor({ ...editor, aktualQtyKemasan: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
                />
              </div>
              <div>
                <label
                  htmlFor="rp-measured"
                  className="block text-xs font-medium text-slate-700"
                >
                  Aktual (Kg)
                </label>
                <input
                  id="rp-measured"
                  type="number"
                  step="any"
                  min="0"
                  value={editor.actualWeightKg}
                  onChange={(e) =>
                    setEditor({ ...editor, actualWeightKg: e.target.value })
                  }
                  className="mt-1 block w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-xs text-slate-900"
                />
                <p className="mt-1 text-xs text-slate-600">
                  Isi hasil timbang aktual. Jika kosong, Aktual (Kg) dihitung
                  dari Aktual Qty × Berat/Kms.
                </p>
              </div>
            </div>

            {activeOrder &&
              activeOrder.manPower > 0 &&
              editor.employeeIds.length > 0 &&
              editor.employeeIds.length < activeOrder.manPower && (
                <p className="rounded-md bg-amber-50 p-2 text-xs text-amber-900">
                  CT Aktual menyesuaikan jumlah MP yang dipilih.
                </p>
              )}
            {livePreview && (
              <div className="rounded-lg border border-slate-200 bg-slate-50 p-3 text-xs">
                <p className="font-semibold text-slate-700">Live Kalkulasi</p>
                <div className="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-3">
                  <div>
                    <span className="text-[10px] text-slate-500">
                      CT Aktual (s)
                    </span>
                    <p className="font-mono font-semibold text-slate-900">
                      {livePreview.effectiveCycleTimeSec
                        ? livePreview.effectiveCycleTimeSec.toFixed(2)
                        : '—'}
                    </p>
                  </div>
                  <div>
                    <span className="text-[10px] text-slate-500">
                      Loading Hours (h)
                    </span>
                    <p className="font-mono font-semibold text-slate-900">
                      {livePreview.loadingHours.toFixed(2)}
                    </p>
                  </div>
                  <div>
                    <span className="text-[10px] text-slate-500">
                      Working Hours (jam-orang)
                    </span>
                    <p className="font-mono font-semibold text-slate-900">
                      {(
                        editor.employeeIds.length *
                        Number(editor.workHoursPerPerson)
                      ).toFixed(2)}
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
                      {editor.aktualQtyKemasan.trim() ||
                      editor.actualWeightKg.trim()
                        ? livePreview.aktualBeratKg.toFixed(1)
                        : '\u2014'}
                    </p>
                  </div>
                  <div>
                    <span className="text-[10px] text-slate-500">
                      Loss Packing (Kg)
                    </span>
                    <p className="font-mono font-semibold text-amber-700">
                      {editor.aktualQtyKemasan.trim() ||
                      editor.actualWeightKg.trim()
                        ? livePreview.lossPacking.toFixed(1)
                        : '–'}
                    </p>
                  </div>
                </div>
              </div>
            )}

            {editor.row.entryId && (
              <DeleteConfirmation
                key={editor.row.entryId}
                defaultOpen={confirmDelete}
                action="reset"
                label="Reset aktual"
                description="Reset data aktual untuk order ini? Order ERP akan kembali ke status belum diisi."
                pending={deleteMutation.isPending}
                onDelete={() => {
                  if (!editor.row.entryId) return
                  setFormError(null)
                  deleteMutation.mutate({
                    type: 'orders',
                    id: editor.row.entryId,
                  })
                }}
              />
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
                disabled={
                  isSaving || deleteMutation.isPending || missingRequiredMaster
                }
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
