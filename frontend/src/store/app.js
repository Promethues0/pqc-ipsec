import { defineStore } from 'pinia'

const TOKEN_KEY = 'zhulong_token'

export const useAppStore = defineStore('app', {
  state: () => ({
    token: localStorage.getItem(TOKEN_KEY) || '',
    // 当前管理员（三员之一）：系统管理员 / 安全管理员 / 审计管理员
    role: '',
    userName: '',
    // 设备信息（来自后端 /settings/version）
    model: 'ZL-IPSEC-G10',
    version: 'V1.0',
    collapsed: false,
  }),
  getters: {
    loggedIn: (s) => !!s.token,
  },
  actions: {
    setSession(token, user) {
      this.token = token
      localStorage.setItem(TOKEN_KEY, token)
      if (user) {
        this.userName = user.realName || user.account || ''
        this.role = user.role || ''
      }
    },
    setUser(user) {
      if (!user) return
      this.userName = user.realName || user.account || ''
      this.role = user.role || ''
    },
    logout() {
      this.token = ''
      this.role = ''
      this.userName = ''
      localStorage.removeItem(TOKEN_KEY)
    },
    toggleCollapsed() {
      this.collapsed = !this.collapsed
    },
  },
})
