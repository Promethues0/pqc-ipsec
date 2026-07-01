<template>
  <div class="page">
    <div class="page-card">
      <div class="card-title">设备证书</div>
      <a-descriptions :column="2" bordered :label-style="{ width: '180px', color: '#4e5969' }" style="margin-bottom: 16px">
        <a-descriptions-item label="证书类型">SM2 设备证书</a-descriptions-item>
        <a-descriptions-item label="状态"><a-tag color="green">有效</a-tag></a-descriptions-item>
        <a-descriptions-item label="主题">CN=ZL-IPSEC-G10, O=烛龙</a-descriptions-item>
        <a-descriptions-item label="颁发者">CN=ZL-SM2-CA, O=烛龙</a-descriptions-item>
        <a-descriptions-item label="有效期">2024/11/21 — 2025/11/21</a-descriptions-item>
        <a-descriptions-item label="指纹(SHA256)">A3:1F:9C:…:7B</a-descriptions-item>
      </a-descriptions>
      <a-space>
        <a-button type="primary" @click="updateVisible = true">证书更新</a-button>
        <a-button @click="msg('已导出证书')">导出证书</a-button>
        <a-button @click="msg('已重新生成 CSR')">生成 CSR</a-button>
      </a-space>
    </div>

    <a-modal v-model:visible="updateVisible" title="证书更新" @ok="ok">
      <a-form :model="form" layout="vertical">
        <a-form-item label="更新方式">
          <a-radio-group v-model="form.mode"><a-radio value="upload">上传新证书</a-radio><a-radio value="csr">在线申请(CSR)</a-radio></a-radio-group>
        </a-form-item>
        <a-form-item v-if="form.mode === 'upload'" label="证书文件"><a-upload :auto-upload="false" draggable tip="支持 .crt / .p12" /></a-form-item>
        <template v-else>
          <a-form-item label="密钥算法"><a-select v-model="form.alg"><a-option value="sm2">SM2</a-option><a-option value="rsa2048">RSA-2048</a-option></a-select></a-form-item>
          <a-form-item label="证书主题(CN)"><a-input v-model="form.cn" /></a-form-item>
        </template>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { Message } from '@arco-design/web-vue'
const updateVisible = ref(false)
const form = reactive({ mode: 'upload', alg: 'sm2', cn: 'ZL-IPSEC-G10' })
function ok() { updateVisible.value = false; Message.success('证书更新成功') }
function msg(t) { Message.success(t) }
</script>

<style scoped>.card-title { font-size: 15px; font-weight: 600; margin-bottom: 16px; }</style>
