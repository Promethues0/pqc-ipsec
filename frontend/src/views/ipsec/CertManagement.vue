<template>
  <div class="page">
    <div class="page-card">
      <div class="toolbar">
        <div class="toolbar-left">
          <a-button type="primary" @click="openImport"><template #icon><icon-upload /></template>导入证书</a-button>
        </div>
        <div class="toolbar-right"><TableTools @refresh="load" /></div>
      </div>
      <a-table :data="certs" :pagination="false" row-key="id" :loading="loading">
        <template #columns>
          <a-table-column title="证书名称" data-index="name" />
          <a-table-column title="证书类型" data-index="type" :width="120" />
          <a-table-column title="颁发者" data-index="issuer" :width="120" />
          <a-table-column title="更新时间" data-index="updatedAt" :width="170" />
          <a-table-column title="有效期" data-index="validity" :width="280" />
          <a-table-column title="操作" :width="120">
            <template #cell="{ record }">
              <div class="action-cell">
                <span class="text-link" @click="renew(record)">更新</span>
                <a-popconfirm content="确认删除该证书？" @ok="delCert(record)"><span class="text-danger">删除</span></a-popconfirm>
              </div>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <div class="pager">
        <a-pagination :total="certTotal" v-model:current="page" v-model:page-size="pageSize" show-total show-jumper show-page-size :page-size-options="[10, 20]" @change="load" @page-size-change="load" />
      </div>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <div class="toolbar-left"><span class="sub-title">第三方 CA 根证书</span></div>
        <div class="toolbar-right">
          <a-button type="primary" @click="openCa()"><template #icon><icon-plus /></template>添加</a-button>
          <TableTools @refresh="load" />
        </div>
      </div>
      <a-table :data="cas" :pagination="false" row-key="id">
        <template #columns>
          <a-table-column title="CA名称" data-index="name" />
          <a-table-column title="根证书" data-index="subject" />
          <a-table-column title="状态" :width="120">
            <template #cell="{ record }"><span class="status-dot" :class="record.status === '有效' ? 'online' : 'offline'">{{ record.status }}</span></template>
          </a-table-column>
          <a-table-column title="操作" :width="120">
            <template #cell="{ record }">
              <div class="action-cell">
                <span class="text-link" @click="openCa(record)">更新</span>
                <a-popconfirm content="确认删除该CA？" @ok="delCa(record)"><span class="text-danger">删除</span></a-popconfirm>
              </div>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </div>

    <a-modal v-model:visible="importVisible" title="导入证书" @ok="doImport">
      <a-form :model="imp" layout="vertical">
        <a-form-item label="证书类型">
          <a-radio-group v-model="imp.type"><a-radio value="sm2">SM2 国密证书</a-radio><a-radio value="rsa">RSA 证书</a-radio></a-radio-group>
        </a-form-item>
        <a-form-item label="证书名称"><a-input v-model="imp.name" placeholder="请输入证书名称" /></a-form-item>
        <a-form-item label="证书文件"><a-upload :auto-upload="false" draggable tip="支持 .crt / .pem / .p12 格式" /></a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="caVisible" :title="caForm.id ? '更新CA根证书' : '导入CA根证书'" @ok="saveCa">
      <a-form :model="caForm" layout="horizontal" auto-label-width>
        <a-form-item label="CA名称" required><a-input v-model="caForm.name" placeholder="请输入CA名称" /></a-form-item>
        <a-form-item label="加密算法" required>
          <a-select v-model="caForm.alg"><a-option value="SM2">SM2</a-option><a-option value="RSA">RSA</a-option><a-option value="ECDSA">ECDSA</a-option></a-select>
        </a-form-item>
        <a-form-item label="证书文件" required>
          <a-upload :auto-upload="false" :show-file-list="false"><template #upload-button><a-button><icon-upload /> 上传文件</a-button></template></a-upload>
          <div class="hint">文件格式：.pem、.crt；</div>
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import TableTools from '@/components/TableTools.vue'
import { ipsecApi } from '@/api'

const certs = ref([])
const certTotal = ref(0)
const cas = ref([])
const page = ref(1)
const pageSize = ref(10)
const loading = ref(false)
const importVisible = ref(false)
const imp = reactive({ type: 'sm2', name: '' })
const caVisible = ref(false)
const caForm = reactive({ id: null, name: '', alg: 'SM2' })

async function load() {
  loading.value = true
  try {
    const d = await ipsecApi.listCerts({ page: page.value, pageSize: pageSize.value })
    certs.value = d.list || []
    certTotal.value = d.total || 0
    cas.value = (await ipsecApi.listCAs()) || []
  } finally {
    loading.value = false
  }
}
onMounted(load)

function openImport() { imp.type = 'sm2'; imp.name = ''; importVisible.value = true }
async function doImport() {
  if (!imp.name) return Message.warning('请输入证书名称')
  try { await ipsecApi.importCert({ name: imp.name, type: imp.type }); importVisible.value = false; Message.success('导入成功'); await load() }
  catch (e) { Message.error(e.message) }
}
function renew() { Message.success('已发起证书更新') }
async function delCert(r) { try { await ipsecApi.deleteCert(r.id); Message.success('已删除'); await load() } catch (e) { Message.error(e.message) } }

function openCa(record) { caForm.id = record ? record.id : null; caForm.name = record ? record.name : ''; caForm.alg = record ? record.alg || 'SM2' : 'SM2'; caVisible.value = true }
async function saveCa() {
  if (!caForm.name) return Message.warning('请输入CA名称')
  try { await ipsecApi.saveCA({ id: caForm.id || 0, name: caForm.name, alg: caForm.alg }); caVisible.value = false; Message.success(caForm.id ? 'CA已更新' : 'CA已导入'); await load() }
  catch (e) { Message.error(e.message) }
}
async function delCa(r) { try { await ipsecApi.deleteCA(r.id); Message.success('已删除'); await load() } catch (e) { Message.error(e.message) } }
</script>

<style scoped>
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
.sub-title { font-size: 15px; font-weight: 600; }
.hint { font-size: 12px; color: #86909c; margin-top: 4px; }
</style>
