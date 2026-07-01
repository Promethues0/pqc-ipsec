<template>
  <a-layout class="basic-layout">
    <a-layout-header class="lh"><AppHeader /></a-layout-header>
    <a-layout class="lbody">
      <a-layout-sider class="ls" :width="app.collapsed ? 48 : 180" breakpoint="lg">
        <AppSidebar />
      </a-layout-sider>
      <a-layout-content class="lc">
        <div class="crumb">
          <a-breadcrumb>
            <a-breadcrumb-item v-if="route.meta.group">{{ route.meta.group }}</a-breadcrumb-item>
            <a-breadcrumb-item>{{ route.meta.title || '首页' }}</a-breadcrumb-item>
          </a-breadcrumb>
        </div>
        <router-view v-slot="{ Component }">
          <keep-alive :max="10"><component :is="Component" /></keep-alive>
        </router-view>
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<script setup>
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/store/app'
import { authApi, settingsApi } from '@/api'
import AppHeader from './AppHeader.vue'
import AppSidebar from './AppSidebar.vue'

const route = useRoute()
const app = useAppStore()

// 刷新后用 token 恢复当前管理员与设备信息
onMounted(async () => {
  if (!app.userName) {
    try { app.setUser(await authApi.me()) } catch { /* 401 已处理 */ }
  }
  try {
    const v = await settingsApi.version()
    if (v.model) app.model = v.model
    if (v.version) app.version = v.version
  } catch { /* ignore */ }
})
</script>

<style scoped>
.basic-layout { height: 100vh; }
.lh { height: 56px; padding: 0; line-height: normal; }
.lbody { height: calc(100vh - 56px); }
.ls { background: #fff; }
.lc { background: var(--flk-content-bg); overflow-y: auto; }
.crumb { padding: 14px 20px 0; }
</style>
