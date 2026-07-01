<template>
  <div class="page">
    <div class="page-card">
      <div class="card-title">密码设置</div>
      <a-form :model="pwd" layout="horizontal" auto-label-width>
        <a-form-item label="必须元素" required>
          <a-checkbox-group v-model="pwd.elements">
            <a-checkbox value="upper">大写字母</a-checkbox>
            <a-checkbox value="lower">小写字母</a-checkbox>
            <a-checkbox value="digit">数字</a-checkbox>
            <a-checkbox value="symbol">特殊字符</a-checkbox>
          </a-checkbox-group>
        </a-form-item>
        <a-form-item label="最小长度" required><a-input-number v-model="pwd.min" :min="6" :max="64" :style="{ width: '280px' }" /></a-form-item>
        <a-form-item label="最大长度" required><a-input-number v-model="pwd.max" :min="8" :max="128" :style="{ width: '280px' }" /></a-form-item>
        <a-form-item label="有效期(天)" required><a-input-number v-model="pwd.expire" :min="1" :max="9999" :style="{ width: '280px' }" /></a-form-item>
        <a-form-item><a-space><a-button type="primary" @click="save('密码设置')">保存</a-button><a-button @click="reset">重置</a-button></a-space></a-form-item>
      </a-form>
    </div>

    <div class="two-col">
      <div class="page-card">
        <div class="card-title">页面超时设置</div>
        <a-form :model="timeout" layout="horizontal" auto-label-width>
          <a-form-item label="页面超时退出" required>
            <a-radio-group v-model="timeout.enabled" type="button"><a-radio :value="true">开启</a-radio><a-radio :value="false">关闭</a-radio></a-radio-group>
          </a-form-item>
          <a-form-item label="超时时间" required><a-input-number v-model="timeout.minutes" :min="1" :max="240" :disabled="!timeout.enabled" :style="{ width: '200px' }"><template #suffix>分钟</template></a-input-number></a-form-item>
          <a-form-item><a-space><a-button type="primary" @click="save('页面超时')">保存</a-button><a-button @click="timeout.minutes=30">重置</a-button></a-space></a-form-item>
        </a-form>
      </div>

      <div class="page-card">
        <div class="card-title">Ukey校验设置</div>
        <a-form :model="ukey" layout="horizontal" auto-label-width>
          <a-form-item label="Ukey校验" required>
            <a-radio-group v-model="ukey.enabled" type="button"><a-radio :value="true">开启</a-radio><a-radio :value="false">关闭</a-radio></a-radio-group>
          </a-form-item>
          <a-form-item><a-space><a-button type="primary" @click="save('Ukey校验')">保存</a-button><a-button @click="ukey.enabled=false">重置</a-button></a-space></a-form-item>
        </a-form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import { settingsApi } from '@/api'
const pwd = reactive({ elements: ['upper', 'lower', 'digit', 'symbol'], min: 8, max: 64, expire: 90 })
const timeout = reactive({ enabled: true, minutes: 30 })
const ukey = reactive({ enabled: true })

onMounted(async () => {
  try {
    const d = await settingsApi.get('login-policy')
    pwd.elements = d.elements || pwd.elements
    pwd.min = d.min ?? pwd.min; pwd.max = d.max ?? pwd.max; pwd.expire = d.expire ?? pwd.expire
    timeout.enabled = d.timeoutEnabled ?? timeout.enabled; timeout.minutes = d.timeoutMinutes ?? timeout.minutes
    ukey.enabled = d.ukey ?? ukey.enabled
  } catch { /* ignore */ }
})
async function save(t) {
  try {
    await settingsApi.put('login-policy', { elements: pwd.elements, min: pwd.min, max: pwd.max, expire: pwd.expire, timeoutEnabled: timeout.enabled, timeoutMinutes: timeout.minutes, ukey: ukey.enabled })
    Message.success(t + '已保存')
  } catch (e) { Message.error(e.message) }
}
function reset() { pwd.elements = ['lower', 'digit']; pwd.min = 8; pwd.max = 64; pwd.expire = 90; Message.success('已重置') }
</script>

<style scoped>
.card-title { font-size: 15px; font-weight: 600; margin-bottom: 16px; }
.two-col { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-top: 16px; }
.two-col .page-card { margin-top: 0; }
@media (max-width: 1000px) { .two-col { grid-template-columns: 1fr; } }
</style>
