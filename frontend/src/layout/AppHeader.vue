<template>
  <div class="app-header">
    <div class="header-left">
      <div class="logo">
        <span class="logo-mark">ZL</span>
        <span class="logo-text">烛龙</span>
      </div>
      <div class="product-name">IPSEC VPN 网关</div>
    </div>
    <div class="header-right">
      <div class="meta">型号：<b>{{ app.model }}</b></div>
      <div class="meta">版本：<b>{{ app.version }}</b></div>
      <a-tooltip content="帮助"><icon-question-circle class="h-icon" /></a-tooltip>
      <a-badge :count="3" dot>
        <icon-notification class="h-icon" />
      </a-badge>
      <a-dropdown trigger="click">
        <div class="user">
          <a-avatar :size="30" :style="{ background: '#b4552d' }"><icon-user /></a-avatar>
          <span class="user-name">{{ app.userName }}</span>
          <icon-down />
        </div>
        <template #content>
          <a-doption disabled>当前角色：{{ app.role }}</a-doption>
          <a-doption @click="onLogout"><template #icon><icon-export /></template>退出登录</a-doption>
        </template>
      </a-dropdown>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useAppStore } from '@/store/app'

const app = useAppStore()
const router = useRouter()
function onLogout() {
  app.logout()
  router.replace('/login')
}
</script>

<style scoped>
.app-header {
  height: 56px;
  background: var(--flk-header-bg);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  color: #fff;
}
.header-left { display: flex; align-items: center; gap: 28px; }
.logo { display: flex; align-items: center; gap: 8px; }
.logo-mark {
  font-weight: 800; font-size: 20px; letter-spacing: -0.02em;
  background: linear-gradient(180deg, #f09d72, #db855c);
  -webkit-background-clip: text; background-clip: text; color: transparent;
}
.logo-text {
  font-size: 18px; font-weight: 600; letter-spacing: 2px;
  background: linear-gradient(180deg, #f3e3d8, #db855c);
  -webkit-background-clip: text; background-clip: text; color: transparent;
}
.product-name { font-size: 16px; font-weight: 500; color: #f1eeea; }
.header-right { display: flex; align-items: center; gap: 20px; }
.meta { font-size: 13px; color: #c9bfb4; }
.meta b { color: #fff; font-weight: 600; }
.h-icon { font-size: 18px; color: #c9bfb4; cursor: pointer; }
.h-icon:hover { color: #fff; }
.user { display: flex; align-items: center; gap: 8px; cursor: pointer; color: #fff; }
.user-name { font-size: 14px; }
</style>
