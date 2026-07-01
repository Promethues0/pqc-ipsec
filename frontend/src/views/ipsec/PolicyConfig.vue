<template>
  <div class="page">
    <div class="page-card">
      <div class="toolbar">
        <div class="toolbar-left">
          <a-button type="primary" @click="openCreate"><template #icon><icon-plus /></template>新建策略</a-button>
          <a-button @click="reload"><template #icon><icon-sync /></template>重载配置</a-button>
        </div>
        <div class="toolbar-right">
          <a-input-search v-model="keyword" placeholder="请输入策略名称" :style="{ width: '240px' }" allow-clear @search="load" @press-enter="load" />
          <TableTools @refresh="load" />
        </div>
      </div>

      <a-table :data="rows" :pagination="false" :bordered="false" row-key="id" :loading="loading" :scroll="{ x: 1100 }">
        <template #columns>
          <a-table-column title="序号" :width="70">
            <template #cell="{ rowIndex }">{{ (page - 1) * pageSize + rowIndex + 1 }}</template>
          </a-table-column>
          <a-table-column title="策略名称" data-index="name" :width="110" />
          <a-table-column title="本端地址" data-index="localAddr" :width="110" />
          <a-table-column title="源地址" data-index="srcTs" :width="130" />
          <a-table-column title="对端地址" data-index="peerAddr" :width="100" />
          <a-table-column title="目的地址" data-index="dstTs" :width="130" />
          <a-table-column title="认证方式" :width="120">
            <template #cell="{ record }">{{ authLabel(record.auth) }}</template>
          </a-table-column>
          <a-table-column title="创建时间" data-index="createdAt" :width="160" />
          <a-table-column title="状态" :width="80">
            <template #cell="{ record }"><a-switch v-model="record.enabled" size="small" @change="toggle(record)" /></template>
          </a-table-column>
          <a-table-column title="操作" :width="90" fixed="right">
            <template #cell="{ record }">
              <div class="action-cell">
                <a-popconfirm content="确认删除该策略？" @ok="remove(record)">
                  <span class="text-danger">删除</span>
                </a-popconfirm>
              </div>
            </template>
          </a-table-column>
        </template>
      </a-table>

      <div class="pager">
        <a-pagination :total="total" v-model:current="page" v-model:page-size="pageSize" show-total show-jumper show-page-size :page-size-options="[10, 20, 50]" @change="load" @page-size-change="load" />
      </div>
    </div>

    <PolicyDrawer v-model:visible="drawer" @saved="onSaved" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import TableTools from '@/components/TableTools.vue'
import PolicyDrawer from './PolicyDrawer.vue'
import { ipsecApi } from '@/api'

const rows = ref([])
const total = ref(0)
const keyword = ref('')
const page = ref(1)
const pageSize = ref(10)
const loading = ref(false)
const drawer = ref(false)

async function load() {
  loading.value = true
  try {
    const d = await ipsecApi.listPolicies({ page: page.value, pageSize: pageSize.value, keyword: keyword.value })
    rows.value = d.list || []
    total.value = d.total || 0
  } finally {
    loading.value = false
  }
}
onMounted(load)

function authLabel(a) { return { psk: '预共享密钥', rsa: '数字证书(RSA)', sm2: '数字证书(SM2)' }[a] || a }
function openCreate() { drawer.value = true }
async function onSaved(p) {
  try { await ipsecApi.createPolicy(p); page.value = 1; await load() }
  catch (e) { Message.error(e.message) }
}
async function remove(r) {
  try { await ipsecApi.deletePolicy(r.id); Message.success('已删除'); await load() }
  catch (e) { Message.error(e.message) }
}
async function toggle(r) {
  try { await ipsecApi.updatePolicy(r.id, r); Message.success(`策略 ${r.name} 已${r.enabled ? '启用' : '停用'}`) }
  catch (e) { Message.error(e.message); r.enabled = !r.enabled }
}
async function reload() {
  try { await ipsecApi.reload(); Message.success('已重载配置（swanctl --load-all）') }
  catch (e) { Message.error(e.message) }
}
</script>

<style scoped>
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
