import { createRouter, createWebHistory } from 'vue-router'
import { useAppStore } from '@/store/app'

const routes = [
  { path: '/login', name: 'login', component: () => import('@/views/Login.vue'), meta: { public: true } },
  { path: '/init', name: 'init', component: () => import('@/views/init/Initialize.vue'), meta: { public: true } },
  {
    path: '/',
    component: () => import('@/layout/BasicLayout.vue'),
    redirect: '/home',
    children: [
      { path: 'home', name: 'home', component: () => import('@/views/home/Dashboard.vue'), meta: { title: '首页' } },

      // IPSec VPN
      { path: 'ipsec/policy', name: 'ipsec-policy', component: () => import('@/views/ipsec/PolicyConfig.vue'), meta: { title: '策略配置', group: 'IPSec VPN' } },
      { path: 'ipsec/sa', name: 'ipsec-sa', component: () => import('@/views/ipsec/SecurityAssociation.vue'), meta: { title: '安全联盟', group: 'IPSec VPN' } },
      { path: 'ipsec/cert', name: 'ipsec-cert', component: () => import('@/views/ipsec/CertManagement.vue'), meta: { title: '证书管理', group: 'IPSec VPN' } },

      // 系统维护
      { path: 'maint/ops', name: 'maint-ops', component: () => import('@/views/maintenance/OpsTools.vue'), meta: { title: '运维工具', group: '系统维护' } },
      { path: 'maint/backup', name: 'maint-backup', component: () => import('@/views/maintenance/Backup.vue'), meta: { title: '系统备份', group: '系统维护' } },
      { path: 'maint/device', name: 'maint-device', component: () => import('@/views/maintenance/DeviceManage.vue'), meta: { title: '设备管理', group: '系统维护' } },
      { path: 'maint/update', name: 'maint-update', component: () => import('@/views/maintenance/SystemUpdate.vue'), meta: { title: '系统更新', group: '系统维护' } },
      { path: 'maint/selfcheck', name: 'maint-selfcheck', component: () => import('@/views/maintenance/SelfCheck.vue'), meta: { title: '设备自检', group: '系统维护' } },
      { path: 'maint/security', name: 'maint-security', component: () => import('@/views/maintenance/SecuritySettings.vue'), meta: { title: '安全设置', group: '系统维护' } },
      { path: 'maint/monitor', name: 'maint-monitor', component: () => import('@/views/maintenance/DeviceMonitor.vue'), meta: { title: '设备监控', group: '系统维护' } },

      // 系统设置
      { path: 'settings/version', name: 'settings-version', component: () => import('@/views/settings/VersionInfo.vue'), meta: { title: '版本信息', group: '系统设置' } },
      { path: 'settings/admin', name: 'settings-admin', component: () => import('@/views/settings/AdminConfig.vue'), meta: { title: '管理员配置', group: '系统设置' } },
      { path: 'settings/network', name: 'settings-network', component: () => import('@/views/settings/NetworkConfig.vue'), meta: { title: '网络配置', group: '系统设置' } },
      { path: 'settings/datetime', name: 'settings-datetime', component: () => import('@/views/settings/DateTime.vue'), meta: { title: '日期与时间', group: '系统设置' } },
      { path: 'settings/cert', name: 'settings-cert', component: () => import('@/views/settings/CertManage.vue'), meta: { title: '证书管理', group: '系统设置' } },
      { path: 'settings/syslog', name: 'settings-syslog', component: () => import('@/views/settings/Syslog.vue'), meta: { title: 'Syslog', group: '系统设置' } },
      { path: 'settings/product', name: 'settings-product', component: () => import('@/views/settings/ProductCustom.vue'), meta: { title: '产品自定义', group: '系统设置' } },
      { path: 'settings/ha', name: 'settings-ha', component: () => import('@/views/settings/HighAvailability.vue'), meta: { title: '高可用', group: '系统设置' } },
      { path: 'settings/login', name: 'settings-login', component: () => import('@/views/settings/LoginConfig.vue'), meta: { title: '管理员登录配置', group: '系统设置' } },
      { path: 'settings/license', name: 'settings-license', component: () => import('@/views/settings/License.vue'), meta: { title: '授权中心', group: '系统设置' } },

      // 日志管理
      { path: 'logs/system', name: 'logs-system', component: () => import('@/views/logs/SystemLog.vue'), meta: { title: '系统日志', group: '日志管理' } },
      { path: 'logs/operation', name: 'logs-operation', component: () => import('@/views/logs/OperationLog.vue'), meta: { title: '操作日志', group: '日志管理' } },
      { path: 'logs/ipsec', name: 'logs-ipsec', component: () => import('@/views/logs/IPSecLog.vue'), meta: { title: 'IPSec VPN日志', group: '日志管理' } },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/home' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to) => {
  const app = useAppStore()
  if (!to.meta.public && !app.loggedIn) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.name === 'login' && app.loggedIn) {
    return { name: 'home' }
  }
  return true
})

export default router
