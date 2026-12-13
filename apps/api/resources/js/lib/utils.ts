import { clsx, type ClassValue } from 'clsx'
import { twMerge } from 'tailwind-merge'

export const cn = (...inputs: ClassValue[]) => twMerge(clsx(inputs))

export function formatDate(value: string | null | undefined): string {
  if (!value) return '—'
  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) return value
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('en-GB', {
    dateStyle: 'medium', timeStyle: 'short', timeZone: 'UTC',
  }).format(date)
}

export const count = (value: number | null | undefined): string =>
  value == null ? '—' : new Intl.NumberFormat('en-GB').format(value)

export const percent = (part: number | null, total: number): string =>
  part == null || total === 0 ? '—' : new Intl.NumberFormat('en-GB', { maximumFractionDigits: 1, style: 'percent' }).format(part / total)

export function human(value: string): string {
  if (value === 'missing') return 'Missing'
  const label = value.replaceAll('_', ' ')
  return label.charAt(0).toUpperCase() + label.slice(1)
}

export function duration(value: number | null): string {
  if (value === null) return '—'
  if (value < 1000) return count(value) + ' ms'
  value = Math.floor(value / 1000)
  return value < 60 ? `${value}s` : `${Math.floor(value / 60)}m ${value % 60}s`
}

export function bytes(value: number | null): string {
  if (value == null) return 'Unknown'
  return value < 1024 ? `${value} B` : `${new Intl.NumberFormat('en', { maximumFractionDigits: 1 }).format(value / 1024)} KB`
}
