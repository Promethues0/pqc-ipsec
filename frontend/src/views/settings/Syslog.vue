<template>
  <div class="page">
    <div class="page-card">
      <a-tabs v-model:active-key="tab">
        <!-- Syslog 服务器 -->
        <a-tab-pane key="server" title="Syslog服务器">
          <div class="toolbar">
            <div class="toolbar-left"><a-button type="primary" @click="open"><template #icon><icon-plus /></template>添加</a-button></div>
            <div class="toolbar-right"><TableTools @refresh="refresh" /></div>
          </div>
          <a-table :data="rows" :pagination="false" row-key="id">
            <template #columns>
              <a-table-column title="服务器地址" data-index="host" />
              <a-table-column title="端口" data-index="port" :width="100" />
              <a-table-column title="协议" data-index="proto" :width="100" />
              <a-table-column title="日志级别" data-index="level" :width="120" />
              <a-table-column title="状态" :width="100"><template #cell="{ record }"><a-switch v-model="record.enabled" size="small" /></template></a-table-column>
              <a-table-column title="操作" :width="120">
                <template #cell="{ record }"><a-popconfirm content="确认删除？" @ok="del(record)"><span class="text-danger">删除</span></a-popconfirm></template>
              </a-table-column>
            </template>
          </a-table>
        </a-tab-pane>

        <!-- 其他配置 -->
        <a-tab-pane key="other" title="其他配置">
          <div class="other-grid">
            <div class="other-panel">
              <div class="op-title">调试日志修改</div>
              <a-form :model="other" layout="horizontal" auto-label-width>
                <a-form-item label="日志级别">
                  <a-radio-group v-model="other.level">
                    <a-radio value="debug">debug</a-radio>
                    <a-radio value="info">info</a-radio>
                    <a-radio value="warning">warning</a-radio>
                    <a-radio value="error">error</a-radio>
                  </a-radio-group>
                </a-form-item>
              </a-form>
            </div>
            <div class="other-panel">
              <div class="op-title">日志存储容量</div>
              <a-form :model="other" layout="horizontal" auto-label-width>
                <a-form-item label="存储周期(天)" required>
                  <a-input-number v-model="other.keepDays" :min="1" :max="3650" :style="{ width: '320px' }" />
                </a-form-item>
                <a-form-item label="存储容量(G)" required>
                  <a-input-number v-model="other.capacity" :min="1" :max="10000" :style="{ width: '320px' }" />
                </a-form-item>
              </a-form>
            </div>
          </div>
          <div class="other-foot">
            <a-button @click="resetOther">重置</a-button>
            <a-button type="primary" @click="saveOther">保存</a-button>
          </div>
        </a-tab-pane>
      </a-tabs>
    </div>

    <a-modal v-model:visible="visible" title="添加 Syslog 服务器" @ok="ok">
      <a-form :model="form" layout="vertical">
        <a-form-item label="服务器地址" required><a-input v-model="form.host" placeholder="如 10.50.91.10" /></a-form-item>
        <a-form-item label="端口"><a-input-number v-model="form.port" :min="1" :max="65535" /></a-form-item>
        <a-form-item label="协议"><a-radio-group v-model="form.proto"><a-radio value="UDP">UDP</a-radio><a-radio value="TCP">TCP</a-radio></a-radio-group></a-form-item>
        <a-form-item label="日志级别"><a-select v-model="form.level"><a-option v-for="l in ['emerg','alert','crit','error','warn','notice','info','debug']" :key="l" :value="l">{{ l }}</a-option></a-select></a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import TableTools from '@/components/TableTools.vue'
import { settingsApi } from '@/api'

const tab = ref('server')
const rows = ref([])
const visible = ref(false)
const form = reactive({ host: '', port: 514, proto: 'UDP', level: 'info' })
const other = reactive({ level: 'debug', keepDays: 180, capacity: 500 })

async function load() {
  try {
    rows.value = (await settingsApi.get('syslog-servers')) || []
    Object.assign(other, await settingsApi.get('syslog-other'))
  } catch { /* ignore */ }
}
onMounted(load)

async function persistServers() {
  try { await settingsApi.put('syslog-servers', rows.value) } catch (e) { Message.error(e.message) }
}
function open() { Object.assign(form, { host: '', port: 514, proto: 'UDP', level: 'info' }); visible.value = true }
async function ok() {
  if (!form.host) return Message.warning('请输入服务器地址')
  rows.value.push({ id: Date.now(), ...form, enabled: true })
  visible.value = false; await persistServers(); Message.success('已添加')
}
async function del(r) { rows.value = rows.value.filter((x) => x.id !== r.id); await persistServers(); Message.success('已删除') }
function refresh() { load(); Message.success('已刷新') }
function resetOther() { other.level = 'debug'; other.keepDays = 180; other.capacity = 500; Message.success('已重置') }
async function saveOther() {
  try { await settingsApi.put('syslog-other', { level: other.level, keepDays: other.keepDays, capacity: other.capacity }); Message.success('其他配置已保存') }
  catch (e) { Message.error(e.message) }
}
</script>

<style scoped>
.other-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; }
.other-panel { border: 1px solid #f0f0f0; border-radius: 8px; padding: 18px 20px; }
.op-title { font-weight: 600; padding-bottom: 14px; margin-bottom: 18px; border-bottom: 1px solid #f0f0f0; }
.other-foot { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; }
@media (max-width: 1000px) { .other-grid { grid-template-columns: 1fr; } }
</style>
