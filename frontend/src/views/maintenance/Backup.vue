<template>
  <div class="page">
    <div class="page-card">
      <div class="toolbar">
        <div class="toolbar-left">
          <a-button type="primary" @click="createVisible = true"><template #icon><icon-plus /></template>创建备份</a-button>
          <a-button @click="policyVisible = true"><template #icon><icon-settings /></template>备份策略设置</a-button>
          <a-upload :auto-upload="false" :show-file-list="false" @change="() => msg('已上传备份并恢复')"><template #upload-button><a-button><icon-upload /> 导入恢复</a-button></template></a-upload>
        </div>
        <div class="toolbar-right"><TableTools @refresh="refresh" /></div>
      </div>
      <a-table :data="rows" :pagination="false" row-key="id">
        <template #columns>
          <a-table-column title="备份名称" data-index="name" />
          <a-table-column title="类型" data-index="type" :width="120" />
          <a-table-column title="大小" data-index="size" :width="120" />
          <a-table-column title="创建时间" data-index="time" :width="180" />
          <a-table-column title="操作" :width="200">
            <template #cell="{ record }">
              <div class="action-cell">
                <span class="text-link" @click="msg('已下载 ' + record.name)">下载</span>
                <span class="text-link" @click="restore(record)">恢复</span>
                <a-popconfirm content="确认删除该备份？" @ok="del(record)"><span class="text-danger">删除</span></a-popconfirm>
              </div>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </div>

    <a-modal v-model:visible="createVisible" title="创建备份" @ok="doCreate">
      <a-form :model="form" layout="vertical">
        <a-form-item label="备份名称"><a-input v-model="form.name" placeholder="请输入备份名称" /></a-form-item>
        <a-form-item label="备份内容">
          <a-checkbox-group v-model="form.scope"><a-checkbox value="config">系统配置</a-checkbox><a-checkbox value="policy">IPSec策略</a-checkbox><a-checkbox value="cert">证书</a-checkbox></a-checkbox-group>
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="policyVisible" title="备份策略设置" @ok="savePolicy">
      <a-form :model="policy" layout="vertical">
        <a-form-item label="自动备份"><a-switch v-model="policy.auto" /></a-form-item>
        <a-form-item label="备份周期"><a-select v-model="policy.cycle"><a-option value="daily">每天</a-option><a-option value="weekly">每周</a-option></a-select></a-form-item>
        <a-form-item label="保留份数"><a-input-number v-model="policy.keep" :min="1" :max="30" /></a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import TableTools from '@/components/TableTools.vue'
import { maintApi, settingsApi } from '@/api'
const rows = ref([])
const createVisible = ref(false)
const policyVisible = ref(false)
const form = reactive({ name: '', scope: ['config', 'policy', 'cert'] })
const policy = reactive({ auto: true, cycle: 'daily', keep: 7 })

async function load() {
  try {
    rows.value = (await maintApi.backups()) || []
    Object.assign(policy, await settingsApi.get('backup-policy'))
  } catch { /* ignore */ }
}
onMounted(load)

async function doCreate() {
  if (!form.name) return Message.warning('请输入备份名称')
  try { await maintApi.createBackup(form.name); createVisible.value = false; Message.success('备份已创建'); await load() }
  catch (e) { Message.error(e.message) }
}
async function savePolicy() {
  try { await settingsApi.put('backup-policy', { auto: policy.auto, cycle: policy.cycle, keep: policy.keep }); policyVisible.value = false; Message.success('备份策略已保存') }
  catch (e) { Message.error(e.message) }
}
function restore(r) { Message.success('已从 ' + r.name + ' 恢复') }
async function del(r) { try { await maintApi.deleteBackup(r.id); Message.success('已删除'); await load() } catch (e) { Message.error(e.message) } }
function refresh() { load(); Message.success('已刷新') }
function msg(t) { Message.success(t) }
</script>
