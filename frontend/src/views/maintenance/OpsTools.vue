<template>
  <div class="page">
    <!-- landing -->
    <template v-if="view === 'home'">
      <div class="hero">
        <div class="hero-text">
          <div class="hero-title">运维工具</div>
          <div class="hero-desc">运维工具提供多种常用运维测试工具，为技术人员进行系统问题排查提供帮助。</div>
        </div>
        <div class="hero-illu"><icon-tool /></div>
      </div>
      <div class="tool-cards">
        <div class="tool-card" v-for="t in tools" :key="t.key">
          <div class="tc-head">
            <div class="tc-ic" :style="{ background: t.bg, color: t.color }"><component :is="t.icon" /></div>
            <a-button type="primary" @click="view = t.key">进入</a-button>
          </div>
          <div class="tc-name">{{ t.title }}</div>
          <div class="tc-desc">{{ t.desc }}</div>
        </div>
      </div>
    </template>

    <!-- tool detail -->
    <div v-else class="page-card">
      <div class="detail-head">
        <a-button type="text" @click="view = 'home'"><template #icon><icon-left /></template>返回</a-button>
        <span class="detail-title">{{ tools.find(t=>t.key===view)?.title }}</span>
      </div>

      <template v-if="view === 'ping'">
        <a-form layout="inline" :model="ping" style="margin-bottom: 16px">
          <a-form-item label="目标IP"><a-input v-model="ping.host" placeholder="如 10.50.78.200" :style="{ width: '220px' }" /></a-form-item>
          <a-form-item label="次数"><a-input-number v-model="ping.count" :min="1" :max="20" /></a-form-item>
          <a-form-item><a-button type="primary" @click="runPing" :loading="ping.loading">开始测试</a-button></a-form-item>
        </a-form>
        <pre class="console">{{ ping.output || '# 等待执行 ping ...' }}</pre>
      </template>

      <template v-else-if="view === 'port'">
        <a-form layout="inline" :model="port" style="margin-bottom: 16px">
          <a-form-item label="目标IP"><a-input v-model="port.host" :style="{ width: '200px' }" /></a-form-item>
          <a-form-item label="端口"><a-input-number v-model="port.port" :min="1" :max="65535" /></a-form-item>
          <a-form-item><a-button type="primary" @click="runPort" :loading="port.loading">测试</a-button></a-form-item>
        </a-form>
        <pre class="console">{{ port.output || '# 等待执行端口探测 ...' }}</pre>
      </template>

      <template v-else>
        <a-space style="margin-bottom: 12px">
          <a-select v-model="debug.module" :style="{ width: '160px' }"><a-option value="charon">charon (IKE)</a-option><a-option value="vpp">VPP</a-option></a-select>
          <a-button type="primary" @click="toggleDebug">{{ debug.running ? '停止采集' : '开始采集' }}</a-button>
          <a-button @click="downloadDebug"><template #icon><icon-download /></template>下载日志</a-button>
        </a-space>
        <pre class="console">{{ debug.output }}</pre>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { Message } from '@arco-design/web-vue'
import { maintApi } from '@/api'

const view = ref('home')
const tools = [
  { key: 'ping', title: 'IP连通性测试', desc: '用于检测主机存活或当前网络的连通情况。', icon: 'icon-wifi', bg: '#e8f3ff', color: '#165dff' },
  { key: 'port', title: '端口连通性测试', desc: '用于测试相应IP地址的对应端口是否提供远程登录服务。', icon: 'icon-link', bg: '#e8fffb', color: '#14c9c9' },
  { key: 'debug', title: '调试日志', desc: '用于系统调试日志下载，以辅助技术人员进行系统问题排查。', icon: 'icon-file', bg: '#f5f0ff', color: '#7b5cff' },
]
const ping = reactive({ host: '10.50.78.200', count: 4, output: '', loading: false })
const port = reactive({ host: '10.50.78.200', port: 4500, output: '', loading: false })
const debug = reactive({ module: 'charon', running: false, output: '# charon 调试日志（log_level=4）\n' })

async function runPing() {
  ping.loading = true; ping.output = ''
  try { ping.output = (await maintApi.ping(ping.host, ping.count)).output }
  catch (e) { Message.error(e.message) } finally { ping.loading = false }
}
async function runPort() {
  port.loading = true; port.output = ''
  try { port.output = (await maintApi.portTest(port.host, port.port)).output }
  catch (e) { Message.error(e.message) } finally { port.loading = false }
}
async function toggleDebug() {
  debug.running = !debug.running
  if (debug.running) {
    try { debug.output = (await maintApi.debugLog(debug.module)).output } catch (e) { Message.error(e.message) }
  }
  Message.info(debug.running ? '已开始采集' : '已停止采集')
}
function downloadDebug() { Message.success('日志已下载') }
</script>

<style scoped>
.hero { background: linear-gradient(120deg, #eaf2ff 0%, #f4f8ff 60%, #fff 100%); border-radius: 8px; padding: 32px 36px; display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; }
.hero-title { font-size: 24px; font-weight: 700; color: #1d2129; }
.hero-desc { color: #4e5969; margin-top: 12px; max-width: 560px; }
.hero-illu { font-size: 72px; color: #94bfff; }
.tool-cards { display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; }
.tool-card { background: #fff; border-radius: 8px; padding: 20px; box-shadow: 0 1px 3px rgba(0,0,0,0.04); }
.tc-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 14px; }
.tc-ic { width: 40px; height: 40px; border-radius: 10px; display: flex; align-items: center; justify-content: center; font-size: 20px; }
.tc-name { font-size: 15px; font-weight: 600; }
.tc-desc { color: #86909c; font-size: 13px; margin-top: 8px; min-height: 36px; }
.detail-head { display: flex; align-items: center; gap: 8px; margin-bottom: 18px; }
.detail-title { font-size: 15px; font-weight: 600; }
.console { background: #0d1117; color: #c9d1d9; border-radius: 6px; padding: 16px; min-height: 240px; font-family: 'SF Mono', Menlo, monospace; font-size: 12.5px; white-space: pre-wrap; }
@media (max-width: 1000px) { .tool-cards { grid-template-columns: 1fr; } }
</style>
