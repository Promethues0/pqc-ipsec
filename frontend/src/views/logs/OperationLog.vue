<template>
  <div class="page">
    <div class="page-card">
      <div class="filter-bar">
        <div class="filter-item"><span>操作人</span>
          <a-select v-model="f.user" placeholder="全部" :style="{ width: '160px' }" allow-clear>
            <a-option v-for="m in ['系统管理员','安全管理员','审计管理员']" :key="m" :value="m">{{ m }}</a-option>
          </a-select>
        </div>
        <div class="filter-item"><span>内容</span><a-input v-model="f.kw" placeholder="请输入" :style="{ width: '200px' }" allow-clear /></div>
        <a-space><a-button type="primary" @click="search">查询</a-button><a-button @click="reset">重置</a-button></a-space>
      </div>
    </div>
    <a-alert
      v-if="chain.checked"
      :type="chain.ok ? 'success' : 'error'"
      style="margin-bottom: 16px"
      :show-icon="true"
    >
      {{ chain.detail }}
      <template v-if="chain.ok"> · HMAC-SM3 链式校验通过</template>
    </a-alert>

    <div class="page-card">
      <div class="toolbar">
        <div class="toolbar-left">
          <a-button @click="exp"><template #icon><icon-export /></template>导出日志</a-button>
          <a-button type="primary" status="success" :loading="verifying" @click="verify">
            <template #icon><icon-safe /></template>校验完整性
          </a-button>
        </div>
        <div class="toolbar-right"><TableTools @refresh="load" /></div>
      </div>
      <a-table :data="rows" :pagination="false" row-key="id" :loading="loading">
        <template #columns>
          <a-table-column title="操作人" data-index="user" :width="130" />
          <a-table-column title="操作内容" data-index="content" />
          <a-table-column title="来源IP" data-index="ip" :width="150" />
          <a-table-column title="级别" :width="90">
            <template #cell="{ record }"><a-tag :color="record.level === '警告' ? 'orange' : 'blue'">{{ record.level }}</a-tag></template>
          </a-table-column>
          <a-table-column title="审计指纹(SM3)" :width="150">
            <template #cell="{ record }"><span class="mac" v-if="record.hmac">{{ record.hmac }}…</span><span v-else>—</span></template>
          </a-table-column>
          <a-table-column title="时间" data-index="time" :width="180" />
        </template>
      </a-table>
      <div class="pager">
        <a-pagination :total="total" v-model:current="page" v-model:page-size="pageSize" show-total show-jumper show-page-size :page-size-options="[10, 20, 50]" @change="load" @page-size-change="load" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import TableTools from '@/components/TableTools.vue'
import { logApi } from '@/api'

const rows = ref([])
const total = ref(0)
const f = reactive({ user: '', kw: '' })
const page = ref(1)
const pageSize = ref(10)
const loading = ref(false)
const verifying = ref(false)
const chain = reactive({ checked: false, ok: false, detail: '' })

async function verify() {
  verifying.value = true
  try {
    const r = await logApi.verifyAudit()
    chain.checked = true
    chain.ok = r.ok
    chain.detail = r.detail
    if (r.ok) Message.success(r.detail)
    else Message.error(r.detail)
  } catch (e) { Message.error(e.message) } finally { verifying.value = false }
}

async function load() {
  loading.value = true
  try {
    const d = await logApi.list('operation', { page: page.value, pageSize: pageSize.value, user: f.user, keyword: f.kw })
    rows.value = d.list || []
    total.value = d.total || 0
  } finally {
    loading.value = false
  }
}
function search() { page.value = 1; load() }
function reset() { f.user = ''; f.kw = ''; page.value = 1; load() }
function exp() { Message.success('已导出日志') }
onMounted(load)
</script>

<style scoped>
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
.mac { font-family: 'SF Mono', Menlo, monospace; font-size: 12px; color: #86909c; }
</style>
