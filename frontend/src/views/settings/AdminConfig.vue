<template>
  <div class="page">
    <div class="page-card">
      <div class="filter-bar" style="margin-bottom: 16px">
        <div class="filter-item"><span>用户名称</span><a-input v-model="f.name" placeholder="请输入内容" :style="{ width: '180px' }" allow-clear /></div>
        <div class="filter-item"><span>角色类型</span>
          <a-select v-model="f.role" placeholder="全部" :style="{ width: '160px' }" allow-clear>
            <a-option v-for="r in roles" :key="r" :value="r">{{ r }}</a-option>
          </a-select>
        </div>
        <div class="filter-item"><span>状态</span>
          <a-select v-model="f.status" placeholder="全部" :style="{ width: '140px' }" allow-clear>
            <a-option value="on">启用</a-option><a-option value="off">停用</a-option>
          </a-select>
        </div>
        <a-space><a-button type="primary" @click="search">查询</a-button><a-button @click="resetFilter">重置</a-button></a-space>
      </div>

      <div class="toolbar">
        <div class="toolbar-left">
          <a-button type="primary" @click="openCreate"><template #icon><icon-plus /></template>创建用户</a-button>
          <a-button status="danger" :disabled="!selected.length" @click="batchDel">批量删除</a-button>
        </div>
        <div class="toolbar-right"><TableTools @refresh="load" /></div>
      </div>

      <a-table :data="rows" :pagination="false" row-key="id" :loading="loading" v-model:selected-keys="selected" :row-selection="{ type: 'checkbox', showCheckedAll: true }">
        <template #columns>
          <a-table-column title="ID" data-index="id" :width="70" />
          <a-table-column title="用户名称" data-index="account" :width="150" />
          <a-table-column title="角色类型" :width="130">
            <template #cell="{ record }"><a-tag :color="roleColor(record.role)">{{ record.role }}</a-tag></template>
          </a-table-column>
          <a-table-column title="状态" :width="90">
            <template #cell="{ record }"><a-switch v-model="record.enabled" size="small" disabled /></template>
          </a-table-column>
          <a-table-column title="用户证书" :width="90">
            <template #cell="{ record }">
              <span v-if="record.hasCert" class="text-link" @click="showCert(record)">查看</span>
              <span v-else style="color:#c9cdd4">—</span>
            </template>
          </a-table-column>
          <a-table-column title="姓名" data-index="realName" :width="100" />
          <a-table-column title="联系电话" data-index="phone" :width="140" />
          <a-table-column title="电子邮箱" data-index="email" :width="180" />
          <a-table-column title="创建时间" data-index="createdAt" :width="120" />
          <a-table-column title="操作" :width="160" fixed="right">
            <template #cell="{ record }">
              <div class="action-cell">
                <span class="text-link" @click="msg('编辑')">编辑</span>
                <span class="text-link" @click="openReset(record)">重置密码</span>
              </div>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <div class="pager">
        <a-pagination :total="total" v-model:current="page" v-model:page-size="pageSize" show-total show-jumper show-page-size :page-size-options="[10, 20, 50]" @change="load" @page-size-change="load" />
      </div>
    </div>

    <!-- 创建用户 -->
    <a-modal v-model:visible="createVisible" title="创建用户" :width="640" @ok="doCreate">
      <div class="sec">基本信息</div>
      <a-row :gutter="16">
        <a-col :span="12"><a-form-item label="用户名" required><a-input v-model="form.account" placeholder="请输入用户名" /></a-form-item></a-col>
        <a-col :span="12"><a-form-item label="角色类型" required><a-select v-model="form.role" placeholder="请选择"><a-option v-for="r in roles" :key="r" :value="r">{{ r }}</a-option></a-select></a-form-item></a-col>
        <a-col :span="12"><a-form-item label="密码" required><a-input-password v-model="form.pwd" placeholder="密码" /></a-form-item></a-col>
        <a-col :span="12"><a-form-item label="确认密码" required><a-input-password v-model="form.pwd2" placeholder="请再次输入" /></a-form-item></a-col>
        <a-col :span="12"><a-form-item label="姓名"><a-input v-model="form.realName" placeholder="请输入用户姓名" /></a-form-item></a-col>
        <a-col :span="12"><a-form-item label="联系电话"><a-input v-model="form.phone" placeholder="请输入手机号码" /></a-form-item></a-col>
        <a-col :span="24"><a-form-item label="电子邮箱"><a-input v-model="form.email" placeholder="请输入电子邮箱" /></a-form-item></a-col>
      </a-row>
      <div class="sec">用户证书</div>
      <a-form-item label="绑定方式" required>
        <a-radio-group v-model="form.bindType"><a-radio value="ukey">Ukey读取</a-radio><a-radio value="file">文件上传</a-radio></a-radio-group>
      </a-form-item>
      <a-form-item label="绑定信息" required>
        <template v-if="form.bindType === 'ukey'">
          <a-input v-model="form.certFp" placeholder="证书指纹展示" readonly :style="{ width: '300px' }" />
          <a-button style="margin-left:10px" @click="form.certFp='A3:1F:9C:7B:…:E2'">读取</a-button>
          <a-button v-if="form.certFp" status="danger" type="text" @click="form.certFp=''">清空</a-button>
        </template>
        <template v-else>
          <a-upload :auto-upload="false" :show-file-list="false" @change="form.certFile='cert.crt'"><template #upload-button><a-button><icon-upload /> 上传文件</a-button></template></a-upload>
          <span v-if="form.certFile" style="margin-left:10px">{{ form.certFile }}</span>
          <a-button v-if="form.certFile" status="danger" type="text" @click="form.certFile=''">清空</a-button>
          <div class="hint">文件格式：*.crt, *.cer, *.der, *.pfx, *.p12</div>
        </template>
      </a-form-item>
    </a-modal>

    <!-- 证书信息 -->
    <a-modal v-model:visible="certVisible" title="证书信息" :footer="false" :width="560">
      <a-descriptions :column="1" :label-style="{ width: '90px', color: '#86909c' }">
        <a-descriptions-item label="主题">CertificateAuthority, CN=ZJCA OCA1, C=CN, O=烛龙</a-descriptions-item>
        <a-descriptions-item label="签发者">CertificateAuthority, CN=ZJCA OCA1, C=CN, O=烛龙</a-descriptions-item>
        <a-descriptions-item label="证书指纹">A3:1F:9C:7B:2D:…:E2</a-descriptions-item>
        <a-descriptions-item label="有效期">2024/11/11 00:00:00 至 2025/11/11 00:00:00</a-descriptions-item>
        <a-descriptions-item label="序列号">andhdkskwi123456</a-descriptions-item>
      </a-descriptions>
    </a-modal>

    <!-- 重置密码 多步流程 -->
    <a-modal v-model:visible="resetVisible" :title="resetStep === 2 ? '重置密码成功' : resetStep === 1 ? '安全员校验' : '重置密码'" :footer="false" :width="520" :mask-closable="false">
      <template v-if="resetStep === 0">
        <a-radio-group v-model="reset.mode" style="margin-bottom: 16px"><a-radio value="default">默认密码</a-radio><a-radio value="custom">自定义</a-radio></a-radio-group>
        <template v-if="reset.mode === 'custom'">
          <a-form layout="horizontal" auto-label-width>
            <a-form-item label="密码" required><a-input-password v-model="reset.pwd" placeholder="密码" /></a-form-item>
            <a-form-item label="确认密码" required><a-input-password v-model="reset.pwd2" placeholder="请再次输入" /></a-form-item>
          </a-form>
        </template>
        <div class="modal-foot"><a-button @click="resetVisible=false">取消</a-button><a-button type="primary" @click="toOfficer">确定</a-button></div>
      </template>
      <template v-else-if="resetStep === 1">
        <p style="color:#4e5969;margin:0 0 16px">请输入安全员密码进行校验</p>
        <a-form layout="horizontal" auto-label-width>
          <a-form-item label="密码" required><a-input-password v-model="reset.officerPwd" placeholder="密码" /></a-form-item>
        </a-form>
        <div class="modal-foot"><a-button @click="resetVisible=false">取消</a-button><a-button type="primary" :loading="resetting" @click="doReset">确定</a-button></div>
      </template>
      <template v-else>
        <div class="reset-ok"><icon-check-circle-fill style="color:#00b42a;font-size:20px" /><b>重置密码成功</b></div>
        <div v-if="reset.newPwd" class="reset-newpwd">
          <span>新密码：{{ reset.newPwd }}</span>
          <a-button type="primary" size="small" @click="copyPwd">复制</a-button>
        </div>
        <div class="modal-foot"><a-button type="primary" @click="resetVisible=false">确定</a-button></div>
      </template>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import TableTools from '@/components/TableTools.vue'
import { adminApi } from '@/api'

const roles = ['系统管理员', '安全管理员', '审计管理员']
const rows = ref([])
const total = ref(0)
const f = reactive({ name: '', role: '', status: '' })
const page = ref(1)
const pageSize = ref(10)
const loading = ref(false)
const selected = ref([])

async function load() {
  loading.value = true
  try {
    const d = await adminApi.list({ page: page.value, pageSize: pageSize.value, name: f.name, role: f.role, status: f.status })
    rows.value = d.list || []
    total.value = d.total || 0
  } finally {
    loading.value = false
  }
}
onMounted(load)
function search() { page.value = 1; load() }
function resetFilter() { f.name = ''; f.role = ''; f.status = ''; page.value = 1; load() }
function roleColor(r) { return r === '系统管理员' ? 'arcoblue' : r === '安全管理员' ? 'green' : 'orange' }

const createVisible = ref(false)
const form = reactive({ account: '', role: '系统管理员', pwd: '', pwd2: '', realName: '', phone: '', email: '', bindType: 'ukey', certFp: '', certFile: '' })
function openCreate() { Object.assign(form, { account: '', role: '系统管理员', pwd: '', pwd2: '', realName: '', phone: '', email: '', bindType: 'ukey', certFp: '', certFile: '' }); createVisible.value = true }
async function doCreate() {
  if (!form.account) return Message.warning('请输入用户名')
  if (form.pwd !== form.pwd2) return Message.warning('两次密码不一致')
  try {
    await adminApi.create({ account: form.account, role: form.role, pwd: form.pwd, realName: form.realName, phone: form.phone, email: form.email, hasCert: !!(form.certFp || form.certFile) })
    createVisible.value = false; Message.success('创建成功'); page.value = 1; await load()
  } catch (e) { Message.error(e.message) }
}

const certVisible = ref(false)
function showCert() { certVisible.value = true }

const resetVisible = ref(false)
const resetStep = ref(0)
const resetting = ref(false)
const reset = reactive({ mode: 'default', pwd: '', pwd2: '', officerPwd: '', newPwd: '', targetId: 0 })
function openReset(r) { Object.assign(reset, { mode: 'default', pwd: '', pwd2: '', officerPwd: '', newPwd: '', targetId: r.id }); resetStep.value = 0; resetVisible.value = true }
function toOfficer() {
  if (reset.mode === 'custom' && reset.pwd !== reset.pwd2) return Message.warning('两次密码不一致')
  resetStep.value = 1
}
async function doReset() {
  if (!reset.officerPwd) return Message.warning('请输入安全员密码')
  resetting.value = true
  try {
    const resp = await adminApi.resetPassword(reset.targetId, { mode: reset.mode, password: reset.pwd, officerPassword: reset.officerPwd })
    reset.newPwd = resp.newPassword || ''
    resetStep.value = 2
  } catch (e) { Message.error(e.message) } finally { resetting.value = false }
}
function copyPwd() { navigator.clipboard?.writeText(reset.newPwd); Message.success('已复制') }

async function batchDel() {
  try { for (const id of selected.value) await adminApi.remove(id); selected.value = []; Message.success('已批量删除'); await load() }
  catch (e) { Message.error(e.message) }
}
function msg(t) { Message.info(t) }
</script>

<style scoped>
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
.sec { font-size: 14px; font-weight: 600; padding-bottom: 8px; margin: 4px 0 16px; border-bottom: 1px solid #f0f0f0; }
.hint { font-size: 12px; color: #86909c; margin-top: 4px; }
.modal-foot { display: flex; justify-content: flex-end; gap: 12px; margin-top: 20px; }
.reset-ok { display: flex; align-items: center; gap: 8px; font-size: 15px; margin-bottom: 14px; }
.reset-newpwd { display: flex; align-items: center; justify-content: space-between; background: #f7f8fa; border-radius: 6px; padding: 12px 16px; }
</style>
