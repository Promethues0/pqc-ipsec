<template>
  <div class="page">
    <div class="page-card">
      <div class="card-title">安全设置</div>
      <a-form :model="form" layout="vertical" style="max-width: 620px">
        <a-form-item label="管理访问白名单">
          <a-textarea v-model="form.whitelist" :auto-size="{ minRows: 3 }" placeholder="每行一个 IP 或网段，如 10.50.91.0/24" />
        </a-form-item>
        <a-form-item label="管理端口"><a-input-number v-model="form.port" :min="1" :max="65535" /></a-form-item>
        <a-form-item label="仅允许 HTTPS 访问"><a-switch v-model="form.httpsOnly" /></a-form-item>
        <a-form-item label="启用国密 SSL (SM2 证书)"><a-switch v-model="form.gmSsl" /></a-form-item>
        <a-form-item label="SSH 远程登录"><a-switch v-model="form.ssh" /></a-form-item>
        <a-form-item label="防暴力破解"><a-switch v-model="form.antiBrute" /></a-form-item>
        <a-form-item label="抗重放窗口"><a-input-number v-model="form.replayWindow" :min="0" :max="1024" /></a-form-item>
        <a-form-item><a-button type="primary" @click="save">保存</a-button></a-form-item>
      </a-form>
    </div>
  </div>
</template>

<script setup>
import { reactive } from 'vue'
import { Message } from '@arco-design/web-vue'
const form = reactive({ whitelist: '10.50.91.0/24', port: 443, httpsOnly: true, gmSsl: true, ssh: false, antiBrute: true, replayWindow: 32 })
function save() { Message.success('安全设置已保存') }
</script>

<style scoped>.card-title { font-size: 15px; font-weight: 600; margin-bottom: 16px; }</style>
