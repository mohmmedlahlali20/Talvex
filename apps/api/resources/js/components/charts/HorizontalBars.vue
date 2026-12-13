<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { init, use, type ECharts } from 'echarts/core'
import { BarChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import { SVGRenderer } from 'echarts/renderers'
import { useTheme } from '@/composables/theme'

use([BarChart, GridComponent, TooltipComponent, SVGRenderer])
const props = defineProps<{label: string; bars: {label:string; value:number; color?:string}[]}>()
const el = ref<HTMLDivElement>()
const {theme} = useTheme()
let chart: ECharts | undefined
let resize: ResizeObserver | undefined
function render() {
  if (!chart || !el.value) return
  const style = getComputedStyle(el.value)
  const color = (name: string) => style.getPropertyValue(name).trim()
  chart.setOption({
    animation:false,
    tooltip:{trigger:'axis',axisPointer:{type:'shadow'},confine:true,backgroundColor:color('--surface'),borderColor:color('--line'),textStyle:{color:color('--ink')}},
    grid:{left:105,right:27,top:4,bottom:20},
    xAxis:{type:'value',minInterval:1,splitLine:{lineStyle:{color:color('--line')}},axisLabel:{color:color('--muted'),fontFamily:'Geist Mono'}},
    yAxis:{type:'category',inverse:true,data:props.bars.map(bar=>bar.label),axisLine:{show:false},axisTick:{show:false},axisLabel:{color:color('--muted'),fontFamily:'Geist',fontSize:12}},
    series:[{type:'bar',barMaxWidth:14,label:{show:true,position:'right',color:color('--ink'),fontFamily:'Geist Mono'},
      data:props.bars.map(bar=>({value:bar.value,itemStyle:{color:color(bar.color ?? '--accent'),borderRadius:[0,3,3,0]}}))}],
  })
}
onMounted(() => {
  if (!el.value) return
  chart=init(el.value,undefined,{renderer:'svg'})
  resize=new ResizeObserver(()=>chart?.resize())
  resize.observe(el.value)
  render()
})
watch(()=>[props.bars,theme.value],render,{flush:'post',deep:true})
onBeforeUnmount(()=>{resize?.disconnect();chart?.dispose()})
</script>

<template>
  <div>
    <div ref="el" class="chart" aria-hidden="true" />
    <ul class="sr-only" :aria-label="label"><li v-for="bar in bars" :key="bar.label">{{ bar.label }}: {{ bar.value }}</li></ul>
  </div>
</template>
