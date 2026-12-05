import { ApiRequestError } from '../auth/api'
import type {
  ImportBatch,
  ImportBatchPage,
  ImportPreview,
  ResolveCaseVariantPayload,
} from './types'

async function parseImportError(response: Response): Promise<ApiRequestError> {
  try {
    const body = (await response.json()) as {
      error?: { code: string; message: string }
    }
    if (body.error) {
      return new ApiRequestError(
        response.status,
        body.error.code,
        body.error.message,
      )
    }
  } catch {
    // Non-JSON error body
  }
  return new ApiRequestError(
    response.status,
    'request_failed',
    `Request failed with status ${response.status}`,
  )
}

export async function listImportBatches(
  page = 1,
  pageSize = 25,
): Promise<ImportBatchPage> {
  const response = await fetch(
    `/api/v1/imports?page=${page}&pageSize=${pageSize}`,
    { credentials: 'same-origin' },
  )
  if (!response.ok) {
    throw await parseImportError(response)
  }
  return (await response.json()) as ImportBatchPage
}

export async function getImportBatch(importId: string): Promise<ImportBatch> {
  const response = await fetch(`/api/v1/imports/${importId}`, {
    credentials: 'same-origin',
  })
  if (!response.ok) {
    throw await parseImportError(response)
  }
  const data = (await response.json()) as { batch: ImportBatch }
  return data.batch
}

export async function getImportPreview(
  importId: string,
  page = 1,
  pageSize = 25,
): Promise<ImportPreview> {
  const response = await fetch(
    `/api/v1/imports/${importId}/preview?page=${page}&pageSize=${pageSize}`,
    { credentials: 'same-origin' },
  )
  if (!response.ok) {
    throw await parseImportError(response)
  }
  return (await response.json()) as ImportPreview
}

export function uploadWorkbook(
  file: File,
  onProgress?: (percent: number) => void,
): Promise<ImportBatch> {
  return new Promise((resolve, reject) => {
    const formData = new FormData()
    formData.append('file', file)

    const xhr = new XMLHttpRequest()
    xhr.open('POST', '/api/v1/imports')
    xhr.withCredentials = true

    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable && onProgress) {
        const pct = Math.min(
          100,
          Math.round((event.loaded / event.total) * 100),
        )
        onProgress(pct)
      }
    }

    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        try {
          const data = JSON.parse(xhr.responseText) as { batch: ImportBatch }
          onProgress?.(100)
          resolve(data.batch)
        } catch {
          reject(
            new ApiRequestError(
              xhr.status,
              'invalid_response',
              'Unexpected server response.',
            ),
          )
        }
        return
      }
      try {
        const body = JSON.parse(xhr.responseText) as {
          error?: { code: string; message: string }
        }
        if (body.error) {
          reject(
            new ApiRequestError(
              xhr.status,
              body.error.code,
              body.error.message,
            ),
          )
          return
        }
      } catch {
        // Non-JSON error body
      }
      reject(
        new ApiRequestError(
          xhr.status,
          'request_failed',
          `Request failed with status ${xhr.status}`,
        ),
      )
    }

    xhr.onerror = () => {
      reject(
        new ApiRequestError(
          0,
          'network_error',
          'Network error while uploading workbook.',
        ),
      )
    }

    xhr.send(formData)
  })
}

export async function recalculateImportDiff(
  importId: string,
): Promise<ImportBatch> {
  const response = await fetch(`/api/v1/imports/${importId}/recalculate`, {
    method: 'POST',
    credentials: 'same-origin',
  })
  if (!response.ok) {
    throw await parseImportError(response)
  }
  const data = (await response.json()) as { batch: ImportBatch }
  return data.batch
}

export async function resolveCaseVariant(
  importId: string,
  payload: ResolveCaseVariantPayload,
): Promise<ImportBatch> {
  const response = await fetch(
    `/api/v1/imports/${importId}/resolve-case-variant`,
    {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        field: payload.field,
        variants: payload.variants,
        action: payload.action,
        canonicalValue: payload.canonicalValue ?? '',
      }),
    },
  )
  if (!response.ok) {
    throw await parseImportError(response)
  }
  const data = (await response.json()) as { batch: ImportBatch }
  return data.batch
}

export async function applyImportBatch(
  importId: string,
  latestExportConfirmed: boolean,
): Promise<ImportBatch> {
  const response = await fetch(`/api/v1/imports/${importId}/apply`, {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ latestExportConfirmed }),
  })
  if (!response.ok) {
    throw await parseImportError(response)
  }
  const data = (await response.json()) as { batch: ImportBatch }
  return data.batch
}

export async function rejectImportBatch(
  importId: string,
  reason: string,
): Promise<ImportBatch> {
  const response = await fetch(`/api/v1/imports/${importId}/reject`, {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ reason }),
  })
  if (!response.ok) {
    throw await parseImportError(response)
  }
  const data = (await response.json()) as { batch: ImportBatch }
  return data.batch
}
