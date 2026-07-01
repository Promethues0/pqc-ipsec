<template>
  <div class="page">
    <div class="page-card">
      <div class="card-title">设备管理</div>
      <a-row :gutter="16">
        <a-col :span="8" v-for="a in actions" :key="a.title">
          <div class="op-card">
            <div class="op-icon" :style="{ background: a.bg, color: a.color }"><component :is="a.icon" /></div>
            <div class="op-body">
              <div class="op-title">{{ a.title }}</div>
              <div class="op-desc">{{ a.desc }}</div>
            </div>
            <a-button :status="a.danger ? 'danger' : 'normal'" :type="a.danger ? 'outline' : 'primary'" @click="confirm(a)">{{ a.btn }}</a-button>
          </div>
        </a-col>
      </a-row>
    </div>
  </div>
</template>

<script setup>
import { Modal, Message } from '@arco-design/web-vue'
import { maintApi } from '@/api'
const actions = [
  { key: 'restart-vpp', title: '重启 VPP 服务', desc: '重启数据面（systemctl restart vpp）', btn: '重启', icon: 'icon-sync', bg: '#e8f3ff', color: '#165dff' },
  { key: 'restart-strongswan', title: '重启 strongSwan', desc: '重启 IKE 控制面（charon）', btn: '重启', icon: 'icon-sync', bg: '#e8f3ff', color: '#165dff' },
  { key: 'reboot', title: '重启设备', desc: '重启整机，业务将中断', btn: '重启设备', icon: 'icon-poweroff', bg: '#fff3e8', color: '#ff7d00', danger: true },
  { key: 'shutdown', title: '关闭设备', desc: '关闭整机电源', btn: '关机', icon: 'icon-poweroff', bg: '#ffece8', color: '#f53f3f', danger: true },
  { key: 'factory-reset', title: '恢复出厂设置', desc: '清空所有配置与策略', btn: '恢复出厂', icon: 'icon-undo', bg: '#ffece8', color: '#f53f3f', danger: true },
  { key: 'flush-tunnels', title: '清空隧道', desc: '断开全部 IPSec 隧道（swanctl --terminate）', btn: '清空', icon: 'icon-close-circle', bg: '#fff3e8', color: '#ff7d00', danger: true },
]
function confirm(a) {
  Modal.confirm({
    title: a.title,
    content: `确认执行「${a.title}」？${a.danger ? '该操作不可恢复，请谨慎。' : ''}`,
    onOk: async () => {
      try { await maintApi.action(a.key); Message.success(a.title + ' 已执行') }
      catch (e) { Message.error(e.message) }
    },
  })
}
</script>

<style scoped>
.card-title { font-size: 15px; font-weight: 600; margin-bottom: 16px; }
.op-card { display: flex; align-items: center; gap: 14px; background: #f7f8fa; border-radius: 8px; padding: 16px; margin-bottom: 16px; }
.op-icon { width: 44px; height: 44px; border-radius: 10px; display: flex; align-items: center; justify-content: center; font-size: 22px; flex-shrink: 0; }
.op-body { flex: 1; min-width: 0; }
.op-title { font-weight: 600; }
.op-desc { font-size: 12px; color: #86909c; margin-top: 2px; }
</style>
