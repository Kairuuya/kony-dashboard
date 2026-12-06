export function referenceKey(value: string) {
  return value.toLocaleLowerCase('id-ID').replace(/[^\p{L}\p{N}]/gu, '')
}

export function referenceScore(query: string, ...fields: string[]): number {
  if (!query) return 0
  const keys = fields.map(referenceKey)
  if (keys.some((key) => key === query)) return 4
  if (keys.some((key) => key.startsWith(query))) return 3
  if (keys.some((key) => key.includes(query))) return 2
  if (query.length < 4 || query.length > 48) return 0

  const limit = query.length >= 8 ? 2 : 1
  const words = fields.flatMap((field) =>
    field.split(/[^\p{L}\p{N}]+/gu).filter(Boolean),
  )
  const candidates = [...keys, ...words.map(referenceKey)]
  for (const candidate of candidates) {
    const prefix = candidate.slice(0, query.length)
    if (prefix.length < query.length - limit) continue
    const row = Array.from({ length: prefix.length + 1 }, (_, index) => index)
    let distance = prefix.length
    for (let i = 0; i < query.length; i++) {
      let diagonal = i
      let left = i + 1
      row[0] = left
      for (const [column, top] of row.entries()) {
        if (column === 0) continue
        left = Math.min(
          top + 1,
          left + 1,
          diagonal + Number(query[i] !== prefix[column - 1]),
        )
        row[column] = left
        diagonal = top
      }
      distance = left
    }
    if (distance <= limit) return 1
  }
  return 0
}
