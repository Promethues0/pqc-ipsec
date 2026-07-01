<template>
  <div class="page">
    <div class="grid">
      <div class="page-card" v-for="m in metrics" :key="m.key">
        <div class="card-head"><span class="card-title">{{ m.title }}</span></div>
        <div class="mini-stats">
          <div class="mini-stat"><div class="ms-val" :style="{ color: m.color }">{{ m.usage }}%</div><div class="ms-label">{{ m.usageLabel }}</div></div>
          <div class="mini-stat"><div class="ms-val" style="color:#f53f3f">{{ m.extra }}</div><div class="ms-label">{{ m.extraLabel }}</div></div>
        </div>
        <EChart :option="areaOption(m)" height="200px" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, computed, onMounted } from 'vue'
import EChart from '@/components/EChart.vue'
import { maintApi } from '@/api'

const data = reactive({ cpu: 0, cpuTemp: 0, cpuSeries: [], mem: 0, memTotal: '', memSeries: [], disk: 0, diskThroughput: '', diskSeries: [] })

const metrics = computed(() => [
  { key: 'cpu', title: 'CPU状态监控', usage: data.cpu, usageLabel: '系统CPU使用率', extra: data.cpuTemp + '℃', extraLabel: 'CPU温度', color: '#b4552d', series: data.cpuSeries },
  { key: 'mem', title: '内存状态监控', usage: data.mem, usageLabel: '内存使用率', extra: data.memTotal, extraLabel: '内存总量', color: '#d99a45', series: data.memSeries },
  { key: 'disk', title: '硬盘状态监控', usage: data.disk, usageLabel: '硬盘使用率', extra: data.diskThroughput, extraLabel: '硬盘读写吞吐', color: '#a89a86', series: data.diskSeries },
])

function areaOption(m) {
  const s = m.series || []
  return {
    tooltip: { trigger: 'axis' },
    grid: { left: 36, right: 16, top: 16, bottom: 28 },
    xAxis: { type: 'category', boundaryGap: false, data: s.map((_, i) => i), axisLabel: { color: '#86909c' }, axisLine: { lineStyle: { color: '#e5e6eb' } } },
    yAxis: { type: 'value', axisLabel: { color: '#86909c', formatter: '{value}%' }, splitLine: { lineStyle: { color: '#f2f3f5' } } },
    series: [{ type: 'line', smooth: true, showSymbol: false, data: s, lineStyle: { color: m.color }, areaStyle: { color: m.color + '33' } }],
  }
}

onMounted(async () => {
  try { Object.assign(data, await maintApi.monitor()) } catch { /* ignore */ }
})
</script>

<style scoped>
.grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.grid .page-card:last-child { grid-column: 1 / -1; }
.card-head { margin-bottom: 12px; }
.card-title { font-size: 15px; font-weight: 600; }
.mini-stats { display: flex; gap: 40px; margin-bottom: 8px; }
.ms-val { font-size: 22px; font-weight: 600; }
.ms-label { font-size: 12px; color: #86909c; margin-top: 2px; }
@media (max-width: 1000px) { .grid { grid-template-columns: 1fr; } }
</style>
