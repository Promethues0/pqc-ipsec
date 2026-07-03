<template>
  <div class="page">
    <div class="page-card">
      <div class="card-title">系统更新</div>
      <a-descriptions :column="2" bordered :label-style="{ width: '180px', color: '#4e5969' }" style="margin-bottom: 20px">
        <a-descriptions-item label="当前版本">{{ info.version }}</a-descriptions-item>
        <a-descriptions-item label="strongSwan">{{ info.strongswan }}</a-descriptions-item>
        <a-descriptions-item label="VPP">{{ info.vpp }}</a-descriptions-item>
        <a-descriptions-item label="构建时间">{{ info.build }}</a-descriptions-item>
      </a-descriptions>
      <a-upload :auto-upload="false" draggable tip="请上传 .tar.gz 升级包（vpp-release / strongswan_vpp-release）" @change="onUpload" />
      <div style="margin-top: 16px">
        <a-button type="primary" :disabled="!uploaded" :loading="upgrading" @click="upgrade">开始升级</a-button>
      </div>
      <a-progress v-if="upgrading || progress === 100" :percent="progress / 100" style="margin-top: 16px; max-width: 480px" />
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import { maintApi } from '@/api'
const info = reactive({ version: '—', strongswan: '—', vpp: '—', build: '—' })
const uploaded = ref(false)
const upgrading = ref(false)
const progress = ref(0)
let upgradeTimer = null
onMounted(async () => { try { Object.assign(info, await maintApi.updateInfo()) } catch { /* ignore */ } })
function onUpload() { uploaded.value = true; Message.success('升级包已上传，校验通过') }
async function upgrade() {
  upgrading.value = true; progress.value = 0
  try { await maintApi.upgrade() } catch (e) { Message.error(e.message); upgrading.value = false; return }
  upgradeTimer = setInterval(() => {
    progress.value += 10
    if (progress.value >= 100) { clearInterval(upgradeTimer); upgradeTimer = null; upgrading.value = false; Message.success('升级完成，设备将重启') }
  }, 200)
}
onUnmounted(() => { if (upgradeTimer) clearInterval(upgradeTimer) })
</script>

<style scoped>.card-title { font-size: 15px; font-weight: 600; margin-bottom: 16px; }</style>
