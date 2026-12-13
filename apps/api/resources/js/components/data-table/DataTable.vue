<script setup lang="ts">
import { computed } from 'vue'
import { Link } from '@inertiajs/vue3'
import { ArrowDown, ArrowDownUp, ArrowUp, ChevronLeft, ChevronRight } from '@lucide/vue'
import { getCoreRowModel, useVueTable } from '@tanstack/vue-table'
import Status from '@/components/shared/Status.vue'
import { count, duration, formatDate } from '@/lib/utils'
import type { CellValue, Column, GridRow, Paginated } from '@/types/control'

const props = withDefaults(defineProps<{
  rows: GridRow[]; columns: Column[]; label: string; empty?: string
  page?: Paginated; sort?: string; direction?: string
}>(), {empty: 'No records match these filters.'})
const emit = defineEmits<{sort: [field: string]}>()

const definitions = computed(() => props.columns.map(column => ({
  id: column.key, header: column.label, accessorFn: (row: GridRow) => row[column.key],
  meta: column,
})))
const table = useVueTable<GridRow>({
  get data() { return props.rows },
  get columns() { return definitions.value },
  getCoreRowModel: getCoreRowModel(),
  getRowId: (row, index) => String(row.id ?? row.code ?? index),
  manualPagination: true,
  manualSorting: true,
})

function column(key: string): Column {
  return props.columns.find(item => item.key === key) ?? {key, label: key}
}
function display(value: CellValue, type: Column['type']) {
  if (value == null || value === '') return '—'
  if (type === 'date') return formatDate(String(value))
  if (type === 'number') return count(Number(value))
  if (type === 'duration') return duration(Number(value))
  if (type === 'boolean') return value ? 'Enabled' : 'Disabled'
  return String(value)
}
function isNumber(type: Column['type']) { return type === 'number' || type === 'rate' }
</script>

<template>
  <div class="table-scroll" role="region" :aria-label="label" tabindex="0">
    <table class="data-table" :aria-label="label">
      <thead>
        <tr v-for="group in table.getHeaderGroups()" :key="group.id">
          <th v-for="header in group.headers" :key="header.id" scope="col" :class="{num:isNumber(column(header.column.id).type)}"
              :aria-sort="column(header.column.id).sort && sort === column(header.column.id).sort ? (direction === 'desc' ? 'descending' : 'ascending') : undefined">
            <button v-if="column(header.column.id).sort" type="button" class="sort-button" @click="emit('sort',column(header.column.id).sort!)">
              {{ column(header.column.id).label }}
              <component :is="sort !== column(header.column.id).sort ? ArrowDownUp : direction === 'desc' ? ArrowDown : ArrowUp" aria-hidden="true" />
            </button>
            <template v-else>{{ column(header.column.id).label }}</template>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in table.getRowModel().rows" :key="row.id">
          <td v-for="cell in row.getVisibleCells()" :key="cell.id"
              :class="{num:isNumber(column(cell.column.id).type), mono:['date','mono','duration'].includes(column(cell.column.id).type ?? ''), nowrap: column(cell.column.id).type === 'date'}">
            <Link v-if="column(cell.column.id).href && cell.getValue() != null"
                class="link" :href="column(cell.column.id).href!.replace(':value', encodeURIComponent(String(cell.getValue()))).replace(':id', encodeURIComponent(String(row.original.id ?? row.original.code)))">
              {{ display(cell.getValue() as CellValue, column(cell.column.id).type) }}
            </Link>
            <Status v-else-if="['status','boolean'].includes(column(cell.column.id).type ?? '') && cell.getValue() != null"
                :value="display(cell.getValue() as CellValue, column(cell.column.id).type)" />
            <span v-else :class="{muted:cell.getValue() == null}">{{ display(cell.getValue() as CellValue, column(cell.column.id).type) }}</span>
          </td>
        </tr>
        <tr v-if="!rows.length"><td :colspan="columns.length"><p class="empty">{{ empty }}</p></td></tr>
      </tbody>
    </table>
  </div>
  <nav v-if="page" class="pager" aria-label="Pagination">
    <span>{{ page.from ?? 0 }}–{{ page.to ?? 0 }} of {{ count(page.total) }}</span>
    <div class="pager-actions">
      <Link v-if="page.prev_page_url" :href="page.prev_page_url" class="icon-button" aria-label="Previous page" preserve-scroll><ChevronLeft /></Link>
      <button v-else class="icon-button" aria-label="Previous page" disabled><ChevronLeft /></button>
      <Link v-if="page.next_page_url" :href="page.next_page_url" class="icon-button" aria-label="Next page" preserve-scroll><ChevronRight /></Link>
      <button v-else class="icon-button" aria-label="Next page" disabled><ChevronRight /></button>
    </div>
  </nav>
</template>
