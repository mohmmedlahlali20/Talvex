import type { Column, Kind } from '@/types/control'

export const labels: Record<Kind,string> = {
  sources: 'Sources', runs: 'Ingestion Runs', explorer: 'Data Explorer', quarantine: 'Quarantine',
}
export const recentColumns: Column[] = [
  {key:'id',label:'Run',type:'mono',href:'/admin/runs/:value'},
  {key:'source',label:'Source',type:'mono',href:'/admin/sources/:value'},
  {key:'phase',label:'Stage'}, {key:'mode',label:'Mode'},
  {key:'status',label:'Status',type:'status'},
  {key:'started',label:'Started (UTC)',type:'date'},
  {key:'duration',label:'Duration',type:'duration'},
]
export const columns: Record<Kind, Column[]> = {
  sources: [
    {key:'code',label:'Source ID',type:'mono',href:'/admin/sources/:value',sort:'code'},
    {key:'name',label:'Source',href:'/admin/sources/:id',sort:'name'},
    {key:'priority',label:'Priority',type:'mono',sort:'priority'},
    {key:'enabled',label:'Live collection',type:'boolean',sort:'status'},
    {key:'access',label:'Access review',type:'status'},
    {key:'acquisition',label:'Acquisition'},
    {key:'assessed_on',label:'Assessed',type:'date'},
    {key:'readiness',label:'Readiness',type:'status'},
    {key:'latest_run',label:'Latest run',type:'mono',href:'/admin/runs/:value'},
    {key:'records',label:'Records',type:'number',sort:'records'},
    {key:'errors',label:'Issues',type:'number'},
    {key:'activity',label:'Last activity (UTC)',type:'date',sort:'activity'},
  ],
  runs: [...recentColumns,
    {key:'finished',label:'Finished (UTC)',type:'date'},
    {key:'discovered',label:'Discovered',type:'number'},
    {key:'collected',label:'Collected',type:'number'},
    {key:'duplicates',label:'Duplicates',type:'number'},
    {key:'valid',label:'Valid',type:'number'},
    {key:'invalid',label:'Invalid',type:'number'},
  ],
  explorer: [
    {key:'title',label:'Posting',href:'/admin/explorer/:id'},
    {key:'occupation',label:'Occupation'}, {key:'source_code',label:'Source',type:'mono',href:'/admin/sources/:value'},
    {key:'mode',label:'Mode'}, {key:'city',label:'City'}, {key:'region',label:'Region'}, {key:'sector',label:'Sector'},
    {key:'dedup_status',label:'Dedup'}, {key:'published_at',label:'Published',type:'date'},
  ],
  quarantine: [
    {key:'posting_id',label:'Record ID',type:'mono',href:'/admin/quarantine/:id'},
    {key:'source_code',label:'Source',type:'mono',href:'/admin/sources/:value'},
    {key:'reason',label:'Reason code',type:'mono'}, {key:'mode',label:'Mode'},
    {key:'run_id',label:'Run',type:'mono',href:'/admin/runs/:value'},
    {key:'created_at',label:'Processed (UTC)',type:'date'},
  ],
}
