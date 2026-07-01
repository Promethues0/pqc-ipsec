<template>
  <div class="page">
    <div class="page-card">
      <div class="card-title">设备信息</div>
      <a-descriptions :column="2" bordered :label-style="{ width: '200px', color: '#4e5969' }">
        <a-descriptions-item label="产品名称">{{ v.product }}</a-descriptions-item>
        <a-descriptions-item label="设备型号">{{ v.model }}</a-descriptions-item>
        <a-descriptions-item label="软件版本">{{ v.version }}</a-descriptions-item>
        <a-descriptions-item label="厂商">{{ v.vendor }}</a-descriptions-item>
        <a-descriptions-item label="序列号">ZL-G10-2026-0001</a-descriptions-item>
        <a-descriptions-item label="构建时间">{{ v.build }}</a-descriptions-item>
      </a-descriptions>
    </div>

    <div class="page-card">
      <div class="card-title">组件版本</div>
      <a-descriptions :column="2" bordered :label-style="{ width: '200px', color: '#4e5969' }">
        <a-descriptions-item label="IKE 控制面">{{ v.strongswan }}</a-descriptions-item>
        <a-descriptions-item label="数据面">{{ v.vpp }}</a-descriptions-item>
        <a-descriptions-item label="国密密码库">{{ v.gmlib }}</a-descriptions-item>
        <a-descriptions-item label="后量子(PQC)">{{ v.pqc }}</a-descriptions-item>
        <a-descriptions-item label="商密协议库">{{ v.tongsuo }}</a-descriptions-item>
        <a-descriptions-item label="SA / 策略下发">kernel-vpp 插件（VPP API）</a-descriptions-item>
        <a-descriptions-item label="转发加速">crypto_native / crypto_ipsecmb（10G 线速）</a-descriptions-item>
      </a-descriptions>
    </div>

    <div class="page-card">
      <div class="card-title">支持的算法套件</div>
      <div class="algo-tags">
        <div class="algo-group"><span class="ag-label">对称加密</span>
          <a-tag v-for="t in ['SM4-CBC','SM4-GCM','AES-128','AES-256','3DES']" :key="t" color="arcoblue">{{ t }}</a-tag>
        </div>
        <div class="algo-group"><span class="ag-label">完整性/PRF</span>
          <a-tag v-for="t in ['HMAC-SM3','SHA-256','SHA-384','SHA-512','MD5']" :key="t" color="green">{{ t }}</a-tag>
        </div>
        <div class="algo-group"><span class="ag-label">认证/签名</span>
          <a-tag v-for="t in ['SM2withSM3','RSA','ECDSA','PSK']" :key="t" color="orange">{{ t }}</a-tag>
        </div>
        <div class="algo-group"><span class="ag-label">密钥交换(DH)</span>
          <a-tag v-for="t in ['modp2048','modp3072','ecp256','ecp384','ecp521']" :key="t" color="purple">{{ t }}</a-tag>
        </div>
        <div class="algo-group"><span class="ag-label">后量子(PQC)</span>
          <a-tag v-for="t in ['ML-KEM-512','ML-KEM-768','ML-KEM-1024','混合 ecp384+mlkem1024']" :key="t" color="magenta">{{ t }}</a-tag>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, onMounted } from 'vue'
import { settingsApi } from '@/api'

const v = reactive({
  product: '—', model: '—', version: '—', vendor: '—', build: '—',
  strongswan: '—', vpp: '—', gmlib: '—', tongsuo: '—',
})
onMounted(async () => {
  try { Object.assign(v, await settingsApi.version()) } catch { /* ignore */ }
})
</script>

<style scoped>
.card-title { font-size: 15px; font-weight: 600; margin-bottom: 16px; }
.algo-tags { display: flex; flex-direction: column; gap: 16px; }
.algo-group { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.ag-label { width: 110px; color: #4e5969; font-size: 13px; }
</style>
