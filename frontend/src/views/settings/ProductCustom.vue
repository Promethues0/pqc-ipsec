<template>
  <div class="page">
    <div class="page-card">
      <div class="card-title">产品LOGO</div>
      <a-form layout="horizontal" auto-label-width>
        <a-form-item label="登录页logo">
          <a-radio-group v-model="logo.login" style="margin-bottom: 12px"><a-radio value="default">默认</a-radio><a-radio value="custom">自定义</a-radio></a-radio-group>
          <div v-if="logo.login === 'custom'" class="up-row">
            <a-upload :auto-upload="false" list-type="picture-card" :limit="1" />
            <span class="tip">推荐尺寸：48 * 48px，支持PNG格式</span>
          </div>
        </a-form-item>
        <a-form-item label="操作台logo">
          <a-radio-group v-model="logo.console" style="margin-bottom: 12px"><a-radio value="default">默认</a-radio><a-radio value="custom">自定义</a-radio></a-radio-group>
          <div v-if="logo.console === 'custom'" class="up-row">
            <a-upload :auto-upload="false" list-type="picture-card" :limit="1" />
            <span class="tip">推荐尺寸：144 * 22px，支持PNG格式</span>
          </div>
        </a-form-item>
        <a-form-item label="浏览器Favicon">
          <a-radio-group v-model="logo.favicon" style="margin-bottom: 12px"><a-radio value="default">默认</a-radio><a-radio value="custom">自定义</a-radio></a-radio-group>
          <div v-if="logo.favicon === 'custom'" class="up-row">
            <a-upload :auto-upload="false" list-type="picture-card" :limit="1" />
            <span class="tip">推荐尺寸：48 * 48px，支持PNG格式</span>
          </div>
        </a-form-item>
        <a-form-item><a-space><a-button type="primary" @click="save('LOGO')">保存</a-button><a-button @click="reset">重置</a-button></a-space></a-form-item>
      </a-form>
    </div>

    <div class="page-card">
      <div class="card-title">产品信息</div>
      <a-form :model="info" layout="horizontal" auto-label-width>
        <a-form-item label="产品名称">
          <a-radio-group v-model="info.nameMode" style="margin-bottom: 12px"><a-radio value="default">默认</a-radio><a-radio value="custom">自定义</a-radio></a-radio-group>
          <a-input v-if="info.nameMode === 'custom'" v-model="info.name" :style="{ width: '320px' }" />
        </a-form-item>
        <a-form-item label="厂商名称">
          <a-radio-group v-model="info.vendorMode" style="margin-bottom: 12px"><a-radio value="default">默认</a-radio><a-radio value="custom">自定义</a-radio></a-radio-group>
          <a-input v-if="info.vendorMode === 'custom'" v-model="info.vendor" :style="{ width: '320px' }" />
        </a-form-item>
        <a-form-item label="登录页标语">
          <a-input v-model="info.slogan" :style="{ width: '420px' }" />
        </a-form-item>
        <a-form-item label="主题色">
          <a-input v-model="info.color" :style="{ width: '200px' }" /><span class="swatch" :style="{ background: info.color }"></span>
        </a-form-item>
        <a-form-item><a-space><a-button type="primary" @click="save('产品信息')">保存</a-button><a-button @click="reset">重置</a-button></a-space></a-form-item>
      </a-form>
    </div>
  </div>
</template>

<script setup>
import { reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import { settingsApi } from '@/api'
const logo = reactive({ login: 'custom', console: 'custom', favicon: 'custom' })
const info = reactive({ nameMode: 'custom', name: '烛龙 IPSEC VPN 网关', vendorMode: 'custom', vendor: '烛龙', slogan: '国密 SM2/SM3/SM4 · 后量子 ML-KEM · 三员管理', color: '#B4552D' })
onMounted(async () => {
  try {
    const d = await settingsApi.get('product')
    Object.assign(info, d)
    if (d.logo) Object.assign(logo, d.logo)
  } catch { /* ignore */ }
})
async function save(t) {
  try { await settingsApi.put('product', { ...info, logo: { ...logo } }); Message.success(t + '已保存') }
  catch (e) { Message.error(e.message) }
}
function reset() { Message.success('已重置为默认') }
</script>

<style scoped>
.card-title { font-size: 15px; font-weight: 600; margin-bottom: 16px; }
.up-row { display: flex; align-items: center; gap: 14px; }
.tip { color: #86909c; font-size: 12px; }
.swatch { display: inline-block; width: 28px; height: 28px; border-radius: 4px; margin-left: 10px; vertical-align: middle; border: 1px solid #e5e6eb; }
</style>
