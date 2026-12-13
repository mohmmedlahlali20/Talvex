export type CellValue = string | number | boolean | null | undefined
export type GridRow = Record<string, CellValue>
export type Column = {
  key: string
  label: string
  type?: 'status' | 'date' | 'number' | 'mono' | 'duration' | 'boolean' | 'rate'
  href?: string
  sort?: string
}
export type Kind = 'sources' | 'runs' | 'explorer' | 'quarantine'
export type Check = { name: string; status: string; detail: string }
export type Run = GridRow & {
  id: number; source: string; phase: string; mode: string; status: string
  started: string; finished: string | null; duration: number | null
  discovered: number | null; collected: number | null; duplicates: number | null
  valid: number | null; invalid: number | null; processingErrors: number | null
}
export type Paginated = {
  data: GridRow[]; total: number; from: number | null; to: number | null
  current_page: number; last_page: number; prev_page_url: string | null; next_page_url: string | null
}
export type Quality = {
  totals: {total: number; valid: number; invalid: number; duplicates: number; processing_errors: number}
  fields: {field: string; present: number; eligible: number; state_eligible: number; missing: number | null; conflicting: number | null}[]
  sources: (GridRow & {source: string; run: number; total: number | null; duplicates: number | null})[]
  latest: string | null; recentErrors: GridRow[]
}
export type SourceOption = {code: string; name: string}
