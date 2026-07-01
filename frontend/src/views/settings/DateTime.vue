<template>
  <div class="page">
    <div class="page-card">
      <div class="card-title">日期与时间</div>
      <a-form :model="form" layout="vertical" style="max-width: 520px">
        <a-form-item label="时间设置方式">
          <a-radio-group v-model="form.mode">
            <a-radio value="manual">自定义时间</a-radio>
            <a-radio value="ntp">NTP 同步</a-radio>
          </a-radio-group>
        </a-form-item>
        <template v-if="form.mode === 'manual'">
          <a-form-item label="当前时间"><a-date-picker show-time v-model="form.time" :style="{ width: '320px' }" /></a-form-item>
        </template>
        <template v-else>
          <a-form-item label="NTP 服务器"><a-input v-model="form.ntp" placeholder="如 ntp.aliyun.com" /></a-form-item>
          <a-form-item label="同步周期(分钟)"><a-input-number v-model="form.interval" :min="1" :max="1440" /></a-form-item>
        </template>
        <a-form-item label="时区"><a-select v-model="form.tz" :style="{ width: '320px' }"><a-option value="Asia/Shanghai">(UTC+8) 北京/上海</a-option><a-option value="UTC">UTC</a-option></a-select></a-form-item>
        <a-form-item><a-button type="primary" @click="save">保存</a-button></a-form-item>
      </a-form>
    </div>
  </div>
</template>

<script setup>
import { reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import { settingsApi } from '@/api'
const form = reactive({ mode: 'ntp', time: '', ntp: 'ntp.aliyun.com', interval: 60, tz: 'Asia/Shanghai' })
onMounted(async () => { try { Object.assign(form, await settingsApi.get('datetime')) } catch { /* ignore */ } })
async function save() {
  try { await settingsApi.put('datetime', { ...form }); Message.success('时间配置已保存') }
  catch (e) { Message.error(e.message) }
}
</script>

<style scoped>.card-title { font-size: 15px; font-weight: 600; margin-bottom: 16px; }</style>
