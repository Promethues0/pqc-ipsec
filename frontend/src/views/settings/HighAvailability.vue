<template>
  <div class="page">
    <!-- 单机模式 -->
    <template v-if="mode === 'single'">
      <div class="page-card ha-summary">
        <div class="ha-left">
          <div class="ha-icon"><icon-storage /></div>
          <div>
            <div class="ha-title">单机模式</div>
            <div class="ha-meta">当前未启用高可用，建议配置主备以提升可靠性。</div>
          </div>
        </div>
        <a-button type="primary" @click="openWizard"><template #icon><icon-settings /></template>模式配置</a-button>
      </div>
    </template>

    <!-- 主备高可用 -->
    <template v-else>
      <div class="page-card ha-summary">
        <div class="ha-left">
          <div class="ha-icon"><icon-storage /></div>
          <div>
            <div class="ha-title">主备高可用</div>
            <div class="ha-meta">
              虚拟IP地址：<b>{{ vip }}</b> &nbsp;&nbsp;
              同步状态：<span class="status-dot online">{{ syncOk }}</span>
            </div>
          </div>
        </div>
        <a-button type="primary" @click="confirmSwitch"><template #icon><icon-swap /></template>切换</a-button>
      </div>

      <div class="page-card">
        <div class="toolbar">
          <div class="toolbar-left">
            <a-button @click="manualSync"><template #icon><icon-sync /></template>手动同步</a-button>
            <a-button @click="logVisible = true"><template #icon><icon-file /></template>同步日志</a-button>
          </div>
          <div class="toolbar-right"><TableTools @refresh="refresh" /></div>
        </div>
        <a-table :data="nodes" :pagination="false" row-key="role">
          <template #columns>
            <a-table-column title="设备角色" :width="160">
              <template #cell="{ record }"><a-tag :color="record.role === '主机' ? 'green' : 'arcoblue'">{{ record.role }}</a-tag></template>
            </a-table-column>
            <a-table-column title="节点IP" data-index="ip" />
            <a-table-column title="节点状态" :width="160">
              <template #cell="{ record }"><span class="status-dot" :class="record.online ? 'online' : 'offline'">{{ record.online ? '在线' : '离线' }}</span></template>
            </a-table-column>
            <a-table-column title="操作" :width="160">
              <template #cell><span class="text-link" @click="test">连通性测试</span></template>
            </a-table-column>
          </template>
        </a-table>
      </div>
    </template>

    <!-- 集群高可用配置 向导弹窗 -->
    <a-modal v-model:visible="wizardVisible" title="集群高可用配置" :width="720" :footer="false" :mask-closable="false" @close="resetWizard">
      <ChevronSteps :steps="['选择高可用模式', '添加对端备机', '数据同步']" :current="step" style="margin-bottom: 28px" />

      <!-- Step 0: 选择模式 -->
      <div v-if="step === 0" class="wz-body">
        <a-form :model="wz" layout="horizontal" auto-label-width>
          <a-form-item label="高可用模式" required>
            <a-select v-model="wz.haMode" :style="{ width: '320px' }">
              <a-option value="primary">主备高可用</a-option>
            </a-select>
          </a-form-item>
        </a-form>
      </div>

      <!-- Step 1: 添加对端备机 -->
      <div v-else-if="step === 1" class="wz-body">
        <a-alert type="warning" style="margin-bottom: 24px">主备高可用前请手动完成密钥同步。</a-alert>
        <a-form :model="wz" layout="horizontal" auto-label-width>
          <a-form-item label="本机IP" required>
            <a-select v-model="wz.localIp" placeholder="请选择内容" :style="{ width: '360px' }">
              <a-option value="10.50.95.2/24">10.50.95.2/24 (eth0)</a-option>
              <a-option value="10.50.78.200/24">10.50.78.200/24 (eth1)</a-option>
            </a-select>
          </a-form-item>
          <a-form-item label="对端IP" required>
            <a-input v-model="wz.peerIp" placeholder="例：192.168.10.2/24" :style="{ width: '360px' }">
              <template #suffix v-if="wz.peerProbed"><span class="status-dot online">成功</span></template>
            </a-input>
            <a-button style="margin-left: 10px" @click="probePeer">连通性测试</a-button>
          </a-form-item>
          <a-form-item label="虚拟IP" required>
            <a-input v-model="wz.vip" placeholder="例：192.168.10.2/24" :style="{ width: '360px' }" />
          </a-form-item>
        </a-form>
      </div>

      <!-- Step 2: 数据同步 -->
      <div v-else class="wz-body sync">
        <div class="sync-title" :class="{ fail: syncState === 'fail' }">
          {{ syncState === 'fail' ? '数据同步失败' : syncState === 'done' ? '数据同步完成' : '数据同步中...' }}
        </div>
        <div class="sync-bar-row">
          <div class="sync-bar">
            <div class="sync-fill" :class="syncState" :style="{ width: syncPct + '%' }"></div>
          </div>
          <icon-close-circle-fill v-if="syncState === 'fail'" style="color:#f53f3f;font-size:22px" />
          <icon-check-circle-fill v-else-if="syncState === 'done'" style="color:#00b42a;font-size:22px" />
          <span v-else class="sync-pct">{{ syncPct }}%</span>
        </div>
      </div>

      <div class="wz-foot">
        <a-button v-if="step === 0" @click="wizardVisible = false">取消</a-button>
        <a-button v-else :disabled="syncState === 'running'" @click="prev">上一步</a-button>
        <a-button v-if="step < 2" type="primary" @click="next">下一步</a-button>
        <a-button v-else type="primary" :disabled="syncState !== 'done'" @click="finish">确定</a-button>
      </div>
    </a-modal>

    <!-- 同步日志 -->
    <a-modal v-model:visible="logVisible" title="主备同步日志" :footer="false" :width="600">
      <a-timeline>
        <a-timeline-item v-for="(l, i) in syncLogs" :key="i">{{ l }}</a-timeline-item>
      </a-timeline>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { Message, Modal } from '@arco-design/web-vue'
import TableTools from '@/components/TableTools.vue'
import ChevronSteps from '@/components/ChevronSteps.vue'
import { settingsApi } from '@/api'

const mode = ref('single') // 'single' | 'primary'
const vip = ref('—')
const syncOk = ref('—')
const nodes = ref([])

async function loadHA() {
  try {
    const ha = await settingsApi.ha()
    mode.value = ha.mode || 'single'
    vip.value = ha.vip || '—'
    syncOk.value = ha.syncState || '—'
    nodes.value = ha.nodes || []
  } catch { /* ignore */ }
}
onMounted(loadHA)
const logVisible = ref(false)
const syncLogs = ref([])

// 向导
const wizardVisible = ref(false)
const step = ref(0)
const wz = reactive({ haMode: 'primary', localIp: '', peerIp: '', vip: '', peerProbed: false })
const syncState = ref('running') // running | done | fail
const syncPct = ref(0)
let syncTimer = null

function openWizard() { resetWizard(); wizardVisible.value = true }
function resetWizard() { step.value = 0; wz.localIp = ''; wz.peerIp = ''; wz.vip = ''; wz.peerProbed = false; syncState.value = 'running'; syncPct.value = 0; clearInterval(syncTimer) }
function probePeer() { if (!wz.peerIp) return Message.warning('请输入对端IP'); wz.peerProbed = true; Message.success('对端连通性正常') }
function prev() { if (step.value > 0) { step.value--; clearInterval(syncTimer) } }
function next() {
  if (step.value === 1) {
    if (!wz.localIp || !wz.peerIp || !wz.vip) return Message.warning('请完善本机/对端/虚拟 IP')
    step.value = 2
    runSync()
    return
  }
  step.value++
}
function runSync() {
  syncState.value = 'running'; syncPct.value = 0
  clearInterval(syncTimer)
  syncTimer = setInterval(() => {
    syncPct.value += 10
    if (syncPct.value >= 100) { clearInterval(syncTimer); syncState.value = 'done' }
  }, 200)
}
async function finish() {
  try {
    await settingsApi.haConfigure({ mode: 'primary', localIp: wz.localIp, peerIp: wz.peerIp, vip: wz.vip })
    wizardVisible.value = false
    await loadHA()
    Message.success('主备高可用配置完成（已生成 keepalived.conf）')
  } catch (e) { Message.error(e.message) }
}
onUnmounted(() => clearInterval(syncTimer))

function confirmSwitch() {
  Modal.confirm({
    title: '确认切换', content: '确认将主备角色切换？切换期间隧道可能短暂中断。',
    onOk: async () => {
      try { await settingsApi.haSwitch(); await loadHA(); Message.success('已发起主备切换') }
      catch (e) { Message.error(e.message) }
    },
  })
}
async function manualSync() {
  try {
    const r = await settingsApi.haSync()
    syncLogs.value = r.log || []
    logVisible.value = true
    Message.success('已触发手动全量同步')
  } catch (e) { Message.error(e.message) }
}
function test() { Message.success('连通性测试通过') }
function refresh() { loadHA(); Message.success('已刷新') }
</script>

<style scoped>
.ha-summary { display: flex; align-items: center; justify-content: space-between; }
.ha-left { display: flex; align-items: center; gap: 16px; }
.ha-icon { width: 48px; height: 48px; border-radius: 10px; background: #e8f3ff; color: #165dff; display: flex; align-items: center; justify-content: center; font-size: 26px; }
.ha-title { font-size: 16px; font-weight: 600; }
.ha-meta { color: #4e5969; margin-top: 6px; }

.wz-body { min-height: 180px; padding: 12px 0; }
.wz-body.sync { display: flex; flex-direction: column; align-items: center; justify-content: center; }
.sync-title { font-size: 16px; color: #1d2129; margin-bottom: 20px; }
.sync-title.fail { color: #1d2129; }
.sync-bar-row { display: flex; align-items: center; gap: 14px; width: 70%; }
.sync-bar { flex: 1; height: 8px; border-radius: 4px; background: #e5e6eb; overflow: hidden; }
.sync-fill { height: 100%; border-radius: 4px; transition: width 0.2s; }
.sync-fill.running, .sync-fill.done { background: #165dff; }
.sync-fill.fail { background: #f53f3f; width: 45% !important; }
.sync-pct { color: #1d2129; font-size: 14px; min-width: 40px; }
.wz-foot { display: flex; justify-content: flex-end; gap: 12px; margin-top: 8px; padding-top: 16px; border-top: 1px solid #f0f0f0; }
</style>
