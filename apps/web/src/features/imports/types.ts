export type ImportStatus =
  | 'uploaded'
  | 'queued'
  | 'validating'
  | 'ready_for_review'
  | 'apply_queued'
  | 'applied'
  | 'rejected'
  | 'superseded'
  | 'failed'
  | 'duplicate_noop'

export interface CaseVariantOption {
  value: string
  count: number
}

export interface ValidationIssue {
  rowNumber: number
  field: string
  code: string
  message: string
  severity: 'error' | 'warning'
  variants?: CaseVariantOption[]
  suggestedCanonical?: string
  resolution?: string
}

export interface ResolveCaseVariantPayload {
  field: string
  variants: string[]
  action: 'keep_separate' | 'merge'
  canonicalValue?: string
}

export interface ImportBatch {
  id: string
  originalFilename: string
  fileSha256: string
  uploadedBy: string
  sourceExportedAt: string | null
  latestExportConfirmed: boolean
  confirmedBy: string | null
  confirmedAt: string | null
  state: ImportStatus
  duplicateOfBatchId: string | null
  totalRows: number
  validRows: number
  invalidRows: number
  newRows: number
  updatedRows: number
  unchangedRows: number
  missingRows: number
  warnings: ValidationIssue[]
  errorSummary: ValidationIssue[]
  rejectionReason: string | null
  uploadedAt: string
  processedAt: string | null
  appliedAt: string | null
}

export interface ImportBatchPage {
  items: ImportBatch[]
  page: number
  pageSize: number
  totalItems: number
}

export interface StagingErrorRow {
  rowNumber: number
  messages: ValidationIssue[]
}

export interface ImportPreview {
  batch: ImportBatch
  errorsPage: StagingErrorRow[]
  errorsTotal: number
  page: number
  pageSize: number
}
