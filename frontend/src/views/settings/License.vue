<template>
  <div class="page">
    <a-alert type="warning" style="margin-bottom: 16px">
      License授权可将在 90 天后到期，请在授权中心查看详情信息，联系厂商进行续费。
    </a-alert>

    <div class="page-card">
      <div class="card-title">License更新</div>
      <a-form layout="horizontal" auto-label-width>
        <a-form-item label="License激活方式" required>
          <a-radio-group v-model="actMode" type="button"><a-radio value="local">本地手动激活</a-radio><a-radio value="online">在线激活</a-radio></a-radio-group>
        </a-form-item>
      </a-form>

      <div class="step"><span class="step-no">1</span>获取授权申请文件</div>
      <a-form layout="horizontal" auto-label-width class="step-form">
        <a-form-item label="产品识别码(SN)" required>
          <a-input v-model="sn" placeholder="XXXX" :style="{ width: '320px' }" />
          <span class="tip">若该项为空，请手工填写设备标签上的序列号</span>
        </a-form-item>
        <a-form-item label="许可结果邮箱" required>
          <a-input v-model="email" placeholder="XXXX" :style="{ width: '320px' }" />
          <span class="tip">该邮箱地址用于接收授权许可文件</span>
        </a-form-item>
        <a-form-item label="获取授权申请文件">
          <a-button type="primary" @click="msg('已下载授权申请文件')"><template #icon><icon-download /></template>下载文件</a-button>
          <span class="tip">该文件用于申请制作授权许可</span>
        </a-form-item>
      </a-form>

      <div class="step"><span class="step-no">2</span>导入授权文件</div>
      <a-form layout="horizontal" auto-label-width class="step-form">
        <a-form-item label="导入授权文件">
          <a-upload :auto-upload="false" :show-file-list="false" @change="msg('授权文件导入成功')"><template #upload-button><a-button><icon-upload /> 上传文件</a-button></template></a-upload>
        </a-form-item>
      </a-form>
    </div>

    <div class="page-card">
      <div class="lic-info-head">
        <span class="card-title" style="margin:0">License信息</span>
        <span>状态：<span class="status-dot online">{{ info.status }}</span> &nbsp;&nbsp; 激活期限：<b>{{ info.period }}</b></span>
      </div>
      <a-table :data="info.resources" :pagination="false" row-key="name">
        <template #columns>
          <a-table-column title="license资源" data-index="name" />
          <a-table-column title="详情" data-index="detail" />
        </template>
      </a-table>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import { settingsApi } from '@/api'
const actMode = ref('local')
const sn = ref('ZL-G10-2026-0001')
const email = ref('admin@zhulong.local')
const info = reactive({ status: '—', period: '—', resources: [] })
onMounted(async () => {
  try { Object.assign(info, await settingsApi.license()) } catch { /* ignore */ }
})
function msg(t) { Message.success(t) }
</script>

<style scoped>
.card-title { font-size: 15px; font-weight: 600; margin-bottom: 16px; }
.step { display: flex; align-items: center; gap: 8px; font-weight: 600; margin: 18px 0 14px; }
.step-no { width: 22px; height: 22px; border-radius: 50%; background: #165dff; color: #fff; font-size: 13px; display: inline-flex; align-items: center; justify-content: center; }
.step-form { padding-left: 30px; }
.tip { color: #86909c; font-size: 12px; margin-left: 12px; }
.lic-info-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; color: #4e5969; }
</style>
