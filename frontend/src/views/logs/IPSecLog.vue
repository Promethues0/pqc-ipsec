<template>
  <div class="page">
    <div class="page-card">
      <div class="filter-bar">
        <div class="filter-item"><span>本地IP</span><a-input v-model="f.localIp" placeholder="请输入" :style="{ width: '200px' }" allow-clear /></div>
        <div class="filter-item"><span>目标IP</span><a-input v-model="f.dstIp" placeholder="请输入" :style="{ width: '200px' }" allow-clear /></div>
        <div class="filter-item"><span>操作内容</span>
          <a-select v-model="f.content" placeholder="请选择内容" :style="{ width: '220px' }" allow-clear>
            <a-option v-for="c in contents" :key="c" :value="c">{{ c }}</a-option>
          </a-select>
        </div>
        <a-space>
          <a-button type="primary" @click="search">查询</a-button>
          <a-button @click="reset">重置</a-button>
        </a-space>
      </div>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <div class="toolbar-left">
          <a-button @click="exp('当前列表')"><template #icon><icon-export /></template>导出当前列表</a-button>
          <a-button @click="exp('所有日志')"><template #icon><icon-export /></template>导出所有日志</a-button>
        </div>
        <div class="toolbar-right"><TableTools @refresh="load" /></div>
      </div>
      <a-table :data="rows" :pagination="false" row-key="id" :loading="loading">
        <template #columns>
          <a-table-column title="本地IP" data-index="localIp" />
          <a-table-column title="目标IP" data-index="dstIp" />
          <a-table-column title="操作内容" data-index="content" />
          <a-table-column title="添加时间" data-index="time" :width="200" />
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
const contents = ['阶段1隧道建立成功', '阶段2隧道建立成功', 'IKE_SA 协商成功', 'CHILD_SA 重协商', 'DPD 检测对端无响应']
const f = reactive({ localIp: '', dstIp: '', content: '' })
const page = ref(1)
const pageSize = ref(10)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const d = await logApi.list('ipsec', { page: page.value, pageSize: pageSize.value, localIp: f.localIp })
    rows.value = d.list || []
    total.value = d.total || 0
  } finally {
    loading.value = false
  }
}
function search() { page.value = 1; load() }
function reset() { f.localIp = ''; f.dstIp = ''; f.content = ''; page.value = 1; load() }
function exp(t) { Message.success('已导出' + t) }
onMounted(load)
</script>

<style scoped>
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
