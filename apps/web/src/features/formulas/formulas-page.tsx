import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  AlertCircle,
  CheckCircle2,
  Code2,
  RotateCcw,
  Sliders,
  Sparkles,
} from 'lucide-react'
import { useState } from 'react'

type FormulaMode = 'structured' | 'dsl'

interface FormulaRule {
  ruleKey: string
  label: string
  description: string
  category: string
  activeMode: FormulaMode
  structuredConfig: Record<string, unknown>
  dslExpression: string
  defaultDslExpression: string
  updatedAt: string
}

interface ValidationResult {
  valid: boolean
  error?: string
  previewResult?: number
  variables: Record<string, string>
}

const DSL_SNIPPETS = [
  { label: 'IF(...)', insert: 'IF(@machine_type = "PACKING", 0, 1)' },
  {
    label: 'AND(...)',
    insert: 'AND(ISNUMBER(@packing_ct), ISNUMBER(@packing_mp))',
  },
  { label: 'OR(...)', insert: 'OR(@quantity <= 0, @packing_ct <= 0)' },
  { label: 'ISNUMBER(x)', insert: 'ISNUMBER(@packing_ct)' },
  { label: 'COALESCE(a,b)', insert: 'COALESCE(@packing_ct, 0)' },
  { label: 'ROUND(x,2)', insert: 'ROUND(@total_loading_hours, 2)' },
]

async function fetchFormulas(): Promise<{
  items: FormulaRule[]
  variables: Record<string, string>
}> {
  const res = await fetch('/api/v1/formulas', { credentials: 'include' })
  if (!res.ok) throw new Error('Gagal memuat daftar rumus')
  return (await res.json()) as {
    items: FormulaRule[]
    variables: Record<string, string>
  }
}

async function validateFormulaDSL(
  dslExpression: string,
): Promise<ValidationResult> {
  const res = await fetch('/api/v1/formulas/validate', {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ dslExpression }),
  })
  if (!res.ok) throw new Error('Gagal memvalidasi rumus')
  return (await res.json()) as ValidationResult
}

async function updateFormulaRule(
  ruleKey: string,
  payload: {
    activeMode: FormulaMode
    structuredConfig: Record<string, unknown>
    dslExpression: string
  },
): Promise<FormulaRule> {
  const res = await fetch(`/api/v1/formulas/${ruleKey}`, {
    method: 'PUT',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  if (!res.ok) {
    const err = (await res.json().catch(() => ({}))) as { message?: string }
    throw new Error(err.message ?? 'Gagal menyimpan rumus')
  }
  return (await res.json()) as FormulaRule
}

export function FormulasPage() {
  const qc = useQueryClient()
  const query = useQuery({
    queryKey: ['formulas'],
    queryFn: fetchFormulas,
  })

  const [selectedKey, setSelectedKey] = useState<string>(
    'packing_loading_hours',
  )
  const rules = query.data?.items ?? []
  const variables = query.data?.variables ?? {}
  const activeRule = rules.find((r) => r.ruleKey === selectedKey) ?? rules[0]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-bold text-slate-900">
          Edit Rumus Kalkulasi
        </h1>
        <p className="text-xs text-slate-500">
          Pilih Mode 1 (Structured Parameter Builder, default) atau Mode 2 (DSL
          Expression Editor dengan snippet &amp; validasi).
        </p>
      </div>

      {query.isLoading && (
        <div className="h-48 animate-pulse rounded-xl bg-slate-100" />
      )}

      {activeRule && (
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
          <div className="space-y-2 rounded-xl border border-slate-200 bg-white p-3">
            <p className="px-2 py-1 text-[11px] font-semibold uppercase tracking-wide text-slate-400">
              Daftar Rumus
            </p>
            {rules.map((r) => (
              <button
                key={r.ruleKey}
                type="button"
                onClick={() => setSelectedKey(r.ruleKey)}
                className={`w-full rounded-lg px-3 py-2.5 text-left transition ${
                  r.ruleKey === activeRule.ruleKey
                    ? 'bg-blue-50 text-blue-900 ring-1 ring-blue-200'
                    : 'hover:bg-slate-50 text-slate-700'
                }`}
              >
                <div className="flex items-center justify-between">
                  <span className="text-xs font-semibold">{r.label}</span>
                  <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-medium uppercase text-slate-600">
                    {r.activeMode}
                  </span>
                </div>
                <p className="mt-0.5 line-clamp-1 text-[11px] text-slate-500">
                  {r.description}
                </p>
              </button>
            ))}
          </div>

          <FormulaEditorPanel
            key={activeRule.ruleKey}
            rule={activeRule}
            variables={variables}
            onSaved={() =>
              void qc.invalidateQueries({ queryKey: ['formulas'] })
            }
          />
        </div>
      )}
    </div>
  )
}

function FormulaEditorPanel({
  rule,
  variables,
  onSaved,
}: {
  rule: FormulaRule
  variables: Record<string, string>
  onSaved: () => void
}) {
  const [mode, setMode] = useState<FormulaMode>(rule.activeMode)
  const [config, setConfig] = useState<Record<string, unknown>>(
    rule.structuredConfig ?? {},
  )
  const [dsl, setDsl] = useState<string>(rule.dslExpression)
  const [validation, setValidation] = useState<ValidationResult | null>(null)

  const validateMut = useMutation({
    mutationFn: () => validateFormulaDSL(dsl),
    onSuccess: (res) => setValidation(res),
  })

  const saveMut = useMutation({
    mutationFn: () =>
      updateFormulaRule(rule.ruleKey, {
        activeMode: mode,
        structuredConfig: config,
        dslExpression: dsl,
      }),
    onSuccess: () => onSaved(),
  })

  const insertSnippet = (snippet: string) => {
    setDsl((prev) => (prev ? `${prev} ${snippet}` : snippet))
    setValidation(null)
  }

  const canSave = mode === 'structured' || validation?.valid === true

  return (
    <div className="space-y-5 rounded-xl border border-slate-200 bg-white p-5 lg:col-span-2">
      <div className="flex flex-col gap-3 border-b border-slate-200 pb-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-base font-semibold text-slate-900">
            {rule.label}
          </h2>
          <p className="text-xs text-slate-500">{rule.description}</p>
        </div>

        <div className="inline-flex rounded-lg border border-slate-200 bg-slate-50 p-1">
          <button
            type="button"
            onClick={() => setMode('structured')}
            className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium ${
              mode === 'structured'
                ? 'bg-white text-slate-900 shadow-sm'
                : 'text-slate-600'
            }`}
          >
            <Sliders className="h-3.5 w-3.5" />
            Mode 1: Structured
          </button>
          <button
            type="button"
            onClick={() => setMode('dsl')}
            className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium ${
              mode === 'dsl'
                ? 'bg-white text-slate-900 shadow-sm'
                : 'text-slate-600'
            }`}
          >
            <Code2 className="h-3.5 w-3.5" />
            Mode 2: DSL Editor
          </button>
        </div>
      </div>

      {mode === 'structured' ? (
        <div className="space-y-4">
          <div className="rounded-lg border border-blue-100 bg-blue-50/70 p-3 text-xs text-blue-900">
            <strong>Rumus Aktif (Human-Readable):</strong> {rule.description}
          </div>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            {Object.entries(config).map(([k, v]) => (
              <label key={k} className="block space-y-1">
                <span className="text-xs font-medium text-slate-700">{k}</span>
                <input
                  type={typeof v === 'number' ? 'number' : 'text'}
                  value={String(v)}
                  onChange={(e) => {
                    const nextVal =
                      typeof v === 'number'
                        ? Number(e.target.value)
                        : e.target.value
                    setConfig((prev) => ({ ...prev, [k]: nextVal }))
                  }}
                  className="w-full rounded-md border border-slate-300 px-3 py-1.5 text-xs text-slate-900"
                />
              </label>
            ))}
          </div>
        </div>
      ) : (
        <div className="space-y-4">
          <div>
            <p className="mb-1.5 text-xs font-semibold text-slate-700">
              Snippet Fungsi (Klik untuk sisipkan)
            </p>
            <div className="flex flex-wrap gap-1.5">
              {DSL_SNIPPETS.map((s) => (
                <button
                  key={s.label}
                  type="button"
                  onClick={() => insertSnippet(s.insert)}
                  className="inline-flex items-center gap-1 rounded-md border border-slate-200 bg-slate-50 px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-100"
                >
                  <Sparkles className="h-3 w-3 text-blue-500" />
                  {s.label}
                </button>
              ))}
            </div>
          </div>

          <div>
            <p className="mb-1.5 text-xs font-semibold text-slate-700">
              Variabel Tersedia
            </p>
            <div className="flex flex-wrap gap-1.5">
              {Object.entries(variables).map(([varName, desc]) => (
                <button
                  key={varName}
                  type="button"
                  title={desc}
                  onClick={() => insertSnippet(`@${varName}`)}
                  className="rounded border border-blue-200 bg-blue-50 px-2 py-0.5 font-mono text-[11px] text-blue-800 hover:bg-blue-100"
                >
                  @{varName}
                </button>
              ))}
            </div>
          </div>

          <div>
            <div className="mb-1 flex items-center justify-between">
              <span className="text-xs font-semibold text-slate-700">
                Ekspresi Rumus (DSL)
              </span>
              <button
                type="button"
                onClick={() => {
                  setDsl(rule.defaultDslExpression)
                  setValidation(null)
                }}
                className="inline-flex items-center gap-1 text-[11px] text-slate-500 hover:text-slate-800"
              >
                <RotateCcw className="h-3 w-3" />
                Reset Default
              </button>
            </div>
            <textarea
              rows={4}
              value={dsl}
              onChange={(e) => {
                setDsl(e.target.value)
                setValidation(null)
              }}
              className="w-full rounded-lg border border-slate-300 p-3 font-mono text-xs text-slate-900"
            />
          </div>

          {validation && (
            <div
              className={`flex items-start gap-2 rounded-lg border p-3 text-xs ${
                validation.valid
                  ? 'border-emerald-200 bg-emerald-50 text-emerald-800'
                  : 'border-red-200 bg-red-50 text-red-800'
              }`}
            >
              {validation.valid ? (
                <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0" />
              ) : (
                <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
              )}
              <div>
                {validation.valid ? (
                  <>
                    <p className="font-semibold">Rumus Valid</p>
                    <p>
                      Simulasi pada data sampel:{' '}
                      <strong>{validation.previewResult}</strong>
                    </p>
                  </>
                ) : (
                  <>
                    <p className="font-semibold">Syntax / Validasi Gagal</p>
                    <p>{validation.error}</p>
                  </>
                )}
              </div>
            </div>
          )}
        </div>
      )}

      <div className="flex items-center justify-end gap-3 border-t border-slate-200 pt-4">
        {mode === 'dsl' && (
          <button
            type="button"
            onClick={() => validateMut.mutate()}
            disabled={validateMut.isPending}
            className="rounded-lg border border-slate-300 px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
          >
            {validateMut.isPending ? 'Memvalidasi...' : 'Validasi Rumus'}
          </button>
        )}
        <button
          type="button"
          onClick={() => saveMut.mutate()}
          disabled={!canSave || saveMut.isPending}
          className="rounded-lg bg-blue-600 px-4 py-2 text-xs font-semibold text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {saveMut.isPending ? 'Menyimpan...' : 'Simpan Rumus'}
        </button>
      </div>
      {saveMut.isSuccess && (
        <p className="text-right text-xs font-medium text-emerald-700">
          Rumus berhasil disimpan.
        </p>
      )}
    </div>
  )
}
