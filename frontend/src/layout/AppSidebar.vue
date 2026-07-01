<template>
  <a-menu
    class="app-menu"
    :selected-keys="[route.name]"
    :open-keys="openKeys"
    :collapsed="app.collapsed"
    show-collapse-button
    @collapse="app.toggleCollapsed()"
    @menu-item-click="onClick"
    @sub-menu-click="onSubClick"
    :style="{ width: app.collapsed ? '48px' : '180px' }"
  >
    <a-menu-item key="home"><template #icon><icon-home /></template>首页</a-menu-item>

    <a-sub-menu key="g-ipsec">
      <template #icon><icon-safe /></template>
      <template #title>IPSec VPN</template>
      <a-menu-item key="ipsec-policy">策略配置</a-menu-item>
      <a-menu-item key="ipsec-sa">安全联盟</a-menu-item>
      <a-menu-item key="ipsec-cert">证书管理</a-menu-item>
    </a-sub-menu>

    <a-sub-menu key="g-maint">
      <template #icon><icon-tool /></template>
      <template #title>系统维护</template>
      <a-menu-item key="maint-ops">运维工具</a-menu-item>
      <a-menu-item key="maint-backup">系统备份</a-menu-item>
      <a-menu-item key="maint-device">设备管理</a-menu-item>
      <a-menu-item key="maint-update">系统更新</a-menu-item>
      <a-menu-item key="maint-selfcheck">设备自检</a-menu-item>
      <a-menu-item key="maint-security">安全设置</a-menu-item>
      <a-menu-item key="maint-monitor">设备监控</a-menu-item>
    </a-sub-menu>

    <a-sub-menu key="g-settings">
      <template #icon><icon-desktop /></template>
      <template #title>系统设置</template>
      <a-menu-item key="settings-version">版本信息</a-menu-item>
      <a-menu-item key="settings-admin">管理员配置</a-menu-item>
      <a-menu-item key="settings-network">网络配置</a-menu-item>
      <a-menu-item key="settings-datetime">日期与时间</a-menu-item>
      <a-menu-item key="settings-cert">证书管理</a-menu-item>
      <a-menu-item key="settings-syslog">Syslog</a-menu-item>
      <a-menu-item key="settings-product">产品自定义</a-menu-item>
      <a-menu-item key="settings-ha">高可用</a-menu-item>
      <a-menu-item key="settings-login">管理员登录配置</a-menu-item>
      <a-menu-item key="settings-license">授权中心</a-menu-item>
    </a-sub-menu>

    <a-sub-menu key="g-logs">
      <template #icon><icon-file /></template>
      <template #title>日志管理</template>
      <a-menu-item key="logs-system">系统日志</a-menu-item>
      <a-menu-item key="logs-operation">操作日志</a-menu-item>
      <a-menu-item key="logs-ipsec">IPSec VPN日志</a-menu-item>
    </a-sub-menu>
  </a-menu>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/store/app'

const route = useRoute()
const router = useRouter()
const app = useAppStore()

const groupOf = (name) => {
  if (name?.startsWith('ipsec')) return 'g-ipsec'
  if (name?.startsWith('maint')) return 'g-maint'
  if (name?.startsWith('settings')) return 'g-settings'
  if (name?.startsWith('logs')) return 'g-logs'
  return ''
}
const openKeys = ref([groupOf(route.name)].filter(Boolean))
watch(() => route.name, (n) => {
  const g = groupOf(n)
  if (g && !openKeys.value.includes(g)) openKeys.value = [g]
})

function onClick(key) { if (key !== route.name) router.push({ name: key }) }
function onSubClick(key, opened) { openKeys.value = opened ? [key] : openKeys.value.filter((k) => k !== key) }
</script>

<style scoped>
.app-menu {
  height: 100%;
  border-right: 1px solid #f0f0f0;
  overflow-y: auto;
}
</style>
