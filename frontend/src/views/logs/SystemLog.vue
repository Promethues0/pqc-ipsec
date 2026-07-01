<template>
  <div class="page">
    <div class="page-card">
      <div class="filter-bar">
        <div class="filter-item"><span>模块</span>
          <a-select v-model="f.module" placeholder="全部" :style="{ width: '160px' }" allow-clear>
            <a-option v-for="m in ['VPP','charon','kernel','system']" :key="m" :value="m">{{ m }}</a-option>
          </a-select>
        </div>
        <div class="filter-item"><span>级别</span>
          <a-select v-model="f.level" placeholder="全部" :style="{ width: '160px' }" allow-clear>
            <a-option v-for="m in ['INFO','WARN','ERROR']" :key="m" :value="m">{{ m }}</a-option>
          </a-select>
        </div>
        <a-space><a-button type="primary" @click="search">查询</a-button><a-button @click="reset">重置</a-button></a-space>
      </div>
    </div>
    <div class="page-card">
      <div class="toolbar">
        <div class="toolbar-left"><a-button @click="exp"><template #icon><icon-export /></template>导出日志</a-button></div>
        <div class="toolbar-right"><TableTools @refresh="load" /></div>
      </div>
      <a-table :data="rows" :pagination="false" row-key="id" :loading="loading">
        <template #columns>
          <a-table-column title="模块" data-index="module" :width="140" />
          <a-table-column title="级别" :width="120">
            <template #cell="{ record }">
              <a-tag :color="record.level === 'ERROR' ? 'red' : record.level === 'WARN' ? 'orange' : 'green'">{{ record.level }}</a-tag>
            </template>
          </a-table-column>
          <a-table-column title="内容" data-index="content" />
          <a-table-column title="时间" data-index="time" :width="200" />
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
const f = reactive({ module: '', level: '' })
const page = ref(1)
const pageSize = ref(10)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const d = await logApi.list('system', { page: page.value, pageSize: pageSize.value, level: f.level })
    rows.value = d.list || []
    total.value = d.total || 0
  } finally {
    loading.value = false
  }
}
function search() { page.value = 1; load() }
function reset() { f.module = ''; f.level = ''; page.value = 1; load() }
function exp() { Message.success('已导出日志') }
onMounted(load)
</script>

<style scoped>
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
