<template>
  <div class="page">
    <!-- 顶部状态卡 -->
    <div class="stat-row">
      <StatCard label="系统状态" :value="ov.systemStatus" value-color="#00b42a" icon="icon-desktop" />
      <StatCard label="开机时间" :value="ov.bootTime" icon="icon-play-circle" icon-color="#bd5a38" icon-bg="#f6e7df" />
      <StatCard label="运行时间" :value="ov.uptime" icon="icon-clock-circle" icon-color="#ff7d00" icon-bg="#fff3e8" />
      <StatCard label="License状态" :value="ov.license" value-color="#00b42a" icon="icon-safe" icon-color="#00b42a" icon-bg="#e8ffea" />
    </div>

    <div class="grid">
      <div class="page-card">
        <div class="card-head">
          <span class="card-title">业务流量监控</span>
          <a-space>
            <a-select v-model="range" :style="{ width: '120px' }" size="small">
              <a-option value="7">最近7天</a-option>
              <a-option value="30">最近30天</a-option>
            </a-select>
            <a-range-picker size="small" :style="{ width: '220px' }" />
          </a-space>
        </div>
        <EChart :option="trafficOption" height="280px" />
      </div>

      <div class="page-card">
        <div class="card-head"><span class="card-title">设备状态监控</span></div>
        <div class="gauges">
          <div class="gauge-item" v-for="g in gauges" :key="g.label">
            <EChart :option="gaugeOption(g)" height="170px" />
            <div class="gauge-legend"><span class="dot" :style="{ background: g.color }"></span>已使用 {{ g.value }}%</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import StatCard from '@/components/StatCard.vue'
import EChart from '@/components/EChart.vue'
import { dashboardApi } from '@/api'

const range = ref('30')
const ov = reactive({ systemStatus: '—', bootTime: '—', uptime: '—', license: '—', cpu: 0, memory: 0, disk: 0 })
const series = reactive({ up: [], down: [] })

const gauges = computed(() => [
  { label: 'CPU使用率', value: ov.cpu, color: '#b4552d' },
  { label: '内存使用率', value: ov.memory, color: '#d99a45' },
  { label: '硬盘使用率', value: ov.disk, color: '#a89a86' },
])

const xAxis = computed(() => series.up.map((_, i) => {
  const h = Math.floor((i / Math.max(series.up.length, 1)) * 24)
  return String(h).padStart(2, '0') + ':' + String((i * 7) % 60).padStart(2, '0')
}))

const trafficOption = computed(() => ({
  color: ['#b4552d', '#d99a45'],
  tooltip: { trigger: 'axis' },
  legend: { data: ['上行流量', '下行流量'], right: 0, top: 0, icon: 'roundRect', itemWidth: 10, itemHeight: 10, textStyle: { color: '#6f6760' } },
  grid: { left: 36, right: 16, top: 36, bottom: 28 },
  xAxis: { type: 'category', boundaryGap: false, data: xAxis.value, axisLine: { lineStyle: { color: '#ece6df' } }, axisTick: { show: false }, axisLabel: { color: '#9a8f86' } },
  yAxis: { type: 'value', splitLine: { lineStyle: { color: '#f3eee8' } }, axisLabel: { color: '#9a8f86' } },
  series: [
    { name: '上行流量', type: 'line', smooth: true, showSymbol: false, data: series.up, itemStyle: { color: '#b4552d' }, lineStyle: { color: '#b4552d', width: 2 }, areaStyle: { color: 'rgba(180,85,45,0.14)' } },
    { name: '下行流量', type: 'line', smooth: true, showSymbol: false, data: series.down, itemStyle: { color: '#d99a45' }, lineStyle: { color: '#d99a45', width: 2 }, areaStyle: { color: 'rgba(217,154,69,0.14)' } },
  ],
}))

function gaugeOption(g) {
  return {
    title: { text: g.value + '%', subtext: g.label, left: 'center', top: '38%', textStyle: { fontSize: 18, color: '#2b2520' }, subtextStyle: { fontSize: 12, color: '#9a8f86' } },
    series: [{
      type: 'pie', radius: ['68%', '84%'], center: ['50%', '50%'], silent: true, label: { show: false },
      data: [
        { value: g.value, itemStyle: { color: g.color, borderRadius: 6 } },
        { value: 100 - g.value, itemStyle: { color: '#f1eae2' } },
      ],
    }],
  }
}

onMounted(async () => {
  try {
    // 两个独立请求并行，缩短首屏等待
    const [o, t] = await Promise.all([dashboardApi.overview(), dashboardApi.traffic()])
    Object.assign(ov, o)
    series.up = t.up || []
    series.down = t.down || []
  } catch (e) { /* http.js 已提示 */ }
})
</script>

<style scoped>
.stat-row { display: flex; gap: 16px; margin-bottom: 16px; }
.grid { display: grid; grid-template-columns: 1.3fr 1fr; gap: 16px; }
.card-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; }
.card-title { font-size: 15px; font-weight: 650; letter-spacing: 0.2px; }
.gauges { display: flex; }
.gauge-item { flex: 1; text-align: center; }
.gauge-legend { font-size: 12px; color: var(--zl-text-2, #6f6760); margin-top: 4px; }
.gauge-legend .dot { display: inline-block; width: 8px; height: 8px; border-radius: 2px; margin-right: 4px; }
@media (max-width: 1100px) { .grid { grid-template-columns: 1fr; } .stat-row { flex-wrap: wrap; } }
</style>
