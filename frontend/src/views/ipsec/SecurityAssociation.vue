<template>
  <div class="page">
    <div class="page-card">
      <div class="toolbar">
        <div class="toolbar-left">
          <a-input-search v-model="keyword" placeholder="请输入策略名称" :style="{ width: '240px' }" allow-clear @search="filterLocal" @press-enter="filterLocal" />
        </div>
        <div class="toolbar-right"><TableTools @refresh="load" /></div>
      </div>

      <a-table :data="rows" :pagination="false" row-key="id" :loading="loading" :scroll="{ x: 1000 }">
        <template #columns>
          <a-table-column title="序号" :width="70">
            <template #cell="{ rowIndex }">{{ (page - 1) * pageSize + rowIndex + 1 }}</template>
          </a-table-column>
          <a-table-column title="策略名称" data-index="name" :width="110" />
          <a-table-column title="本端地址" data-index="localAddr" :width="110" />
          <a-table-column title="对端地址" data-index="peerAddr" :width="110" />
          <a-table-column title="出/入流量" :width="140">
            <template #cell="{ record }">{{ record.outBytes }} / {{ record.inBytes }}</template>
          </a-table-column>
          <a-table-column title="源地址" data-index="srcNet" :width="140" />
          <a-table-column title="目的地址" data-index="dstNet" :width="140" />
          <a-table-column title="IKE" data-index="ike" :width="100" />
          <a-table-column title="安全协议" :width="120">
            <template #cell="{ record }"><a-tag color="arcoblue" v-if="record.proto && record.proto.startsWith('SM4')">{{ record.proto }}</a-tag><span v-else>{{ record.proto }}</span></template>
          </a-table-column>
        </template>
      </a-table>

      <div class="pager">
        <a-pagination :total="total" v-model:current="page" v-model:page-size="pageSize" show-total show-jumper show-page-size :page-size-options="[10, 20, 50]" @change="load" @page-size-change="load" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import TableTools from '@/components/TableTools.vue'
import { ipsecApi } from '@/api'

const rows = ref([])
const total = ref(0)
const keyword = ref('')
const page = ref(1)
const pageSize = ref(10)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const d = await ipsecApi.listSAs({ page: page.value, pageSize: pageSize.value })
    rows.value = d.list || []
    total.value = d.total || 0
  } finally {
    loading.value = false
  }
}
function filterLocal() { page.value = 1; load() }
onMounted(load)
</script>

<style scoped>
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
