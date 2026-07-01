<template>
  <div class="login-page">
    <div class="brand">
      <span class="brand-mark">ZL</span>
      <span class="brand-text">烛龙 IPSEC VPN 网关</span>
    </div>

    <div class="hero">
      <div class="shield">
        <icon-safe />
      </div>
      <div class="ring ring-1"></div>
      <div class="ring ring-2"></div>
      <div class="cube cube-a"></div>
      <div class="cube cube-b"></div>
      <div class="cube cube-c"></div>
      <div class="cube cube-d"></div>
    </div>

    <div class="login-card">
      <div class="login-title">欢迎登录</div>
      <a-form :model="form" layout="vertical" @submit="onSubmit">
        <a-form-item field="user" hide-label>
          <a-input v-model="form.user" placeholder="请输入用户名" size="large" allow-clear>
            <template #prefix><icon-user /></template>
          </a-input>
        </a-form-item>
        <a-form-item field="pwd" hide-label>
          <a-input-password v-model="form.pwd" placeholder="请输入密码" size="large" allow-clear>
            <template #prefix><icon-lock /></template>
          </a-input-password>
        </a-form-item>
        <a-form-item field="captcha" hide-label>
          <div class="captcha-row">
            <a-input v-model="form.captcha" placeholder="请输入验证码" size="large">
              <template #prefix><icon-safe /></template>
            </a-input>
            <div class="captcha-img" @click="refreshCaptcha" title="点击刷新" v-html="captchaSvg"></div>
          </div>
        </a-form-item>
        <a-button type="primary" long size="large" html-type="submit" :loading="loading">登录</a-button>
      </a-form>
      <div class="login-foot">国密 SM2/SM3/SM4 · 后量子 ML-KEM · 三员管理</div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { useAppStore } from '@/store/app'
import { authApi } from '@/api'

const router = useRouter()
const route = useRoute()
const app = useAppStore()

const form = reactive({ user: 'admin', pwd: 'admin123', captcha: '' })
const loading = ref(false)
const captchaSvg = ref('')
const captchaId = ref('')

async function refreshCaptcha() {
  form.captcha = ''
  try {
    const { id, svg } = await authApi.captcha()
    captchaId.value = id
    captchaSvg.value = svg
  } catch { /* http.js 已提示 */ }
}
onMounted(refreshCaptcha)

async function onSubmit() {
  if (!form.user) return Message.warning('请输入用户名')
  loading.value = true
  try {
    const data = await authApi.login(form.user, form.pwd, form.captcha, captchaId.value)
    app.setSession(data.token, data.user)
    Message.success('登录成功')
    router.replace(route.query.redirect || '/home')
  } catch (e) {
    Message.error(e.message || '登录失败')
    refreshCaptcha() // 服务端验证码一次性，失败后刷新
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  height: 100vh;
  position: relative;
  background: radial-gradient(120% 120% at 20% 30%, #3a2a1f 0%, #251d16 45%, #17120e 100%);
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: flex-end;
}
.brand { position: absolute; top: 22px; left: 28px; display: flex; align-items: center; gap: 10px; z-index: 3; }
.brand-mark { font-weight: 800; font-size: 22px; letter-spacing: -0.02em; background: linear-gradient(180deg, #f09d72, #db855c); -webkit-background-clip: text; background-clip: text; color: transparent; }
.brand-text { color: #f3e3d8; font-size: 18px; font-weight: 600; letter-spacing: 1px; }

.hero { position: absolute; left: 6%; top: 50%; transform: translateY(-50%); width: 480px; height: 480px; }
.shield {
  position: absolute; left: 150px; top: 150px; width: 160px; height: 160px; border-radius: 28px;
  background: linear-gradient(160deg, #db855c, #b4552d);
  display: flex; align-items: center; justify-content: center; font-size: 76px; color: #ffe8db;
  box-shadow: 0 24px 60px rgba(180, 85, 45, 0.5); z-index: 2;
}
.ring { position: absolute; border-radius: 50%; border: 2px dashed rgba(219, 133, 92, 0.35); }
.ring-1 { left: 110px; top: 110px; width: 240px; height: 240px; animation: spin 18s linear infinite; }
.ring-2 { left: 70px; top: 70px; width: 320px; height: 320px; border-color: rgba(219, 133, 92, 0.18); animation: spin 30s linear infinite reverse; }
.cube { position: absolute; width: 54px; height: 54px; border-radius: 12px; background: linear-gradient(160deg, #4b2d1f, #2d2018); box-shadow: 0 10px 24px rgba(0,0,0,0.3); }
.cube-a { left: 20px; top: 90px; }
.cube-b { left: 360px; top: 70px; }
.cube-c { left: 30px; top: 340px; }
.cube-d { left: 380px; top: 330px; }
@keyframes spin { to { transform: rotate(360deg); } }

.login-card {
  position: relative; z-index: 3; width: 380px; margin-right: 8%;
  background: rgba(255, 255, 255, 0.97); border-radius: 12px; padding: 36px 32px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
}
.login-title { font-size: 24px; font-weight: 600; color: #1d2129; margin-bottom: 26px; }
.captcha-row { display: flex; gap: 10px; width: 100%; }
.captcha-img {
  width: 110px; height: 46px; flex-shrink: 0; border-radius: 6px; overflow: hidden;
  display: flex; align-items: center; justify-content: center; cursor: pointer; user-select: none;
  border: 1px solid var(--zl-line, #e7d3c6); background: #f7f0ea;
}
.captcha-img :deep(svg) { width: 100%; height: 100%; }
.login-foot { margin-top: 16px; text-align: center; color: #86909c; font-size: 12px; }
</style>
