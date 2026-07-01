<template>
  <div ref="el" :style="{ width: '100%', height: height }"></div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
// 按需引入：本项目仅用 line/pie + grid/tooltip/legend/title，避免打包整个 echarts
import * as echarts from 'echarts/core'
import { LineChart, PieChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent, TitleComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
echarts.use([LineChart, PieChart, GridComponent, TooltipComponent, LegendComponent, TitleComponent, CanvasRenderer])

const props = defineProps({
  option: { type: Object, required: true },
  height: { type: String, default: '260px' },
})

const el = ref(null)
let chart = null

function render() {
  if (!chart && el.value) chart = echarts.init(el.value)
  if (chart) chart.setOption(props.option, true)
}
function resize() { chart && chart.resize() }

onMounted(() => { nextTick(render); window.addEventListener('resize', resize) })
onBeforeUnmount(() => { window.removeEventListener('resize', resize); chart && chart.dispose(); chart = null })
watch(() => props.option, render, { deep: true })
</script>
