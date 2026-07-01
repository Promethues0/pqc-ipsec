// Thin fetch wrapper for the 烛龙 mgmt-api backend.
// - injects Bearer token from the app store
// - unwraps the {code,data,msg} envelope (returns data, throws on code!=0)
// - on 401 clears auth and redirects to /login
import { useAppStore } from '@/store/app'
import router from '@/router'
import { Message } from '@arco-design/web-vue'

const BASE = import.meta.env.VITE_API_BASE || '/api'

function buildQuery(params) {
  if (!params) return ''
  const q = new URLSearchParams()
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== null && v !== '') q.append(k, v)
  })
  const s = q.toString()
  return s ? '?' + s : ''
}

async function request(method, url, { params, body } = {}) {
  const app = useAppStore()
  const headers = { 'Content-Type': 'application/json' }
  if (app.token) headers.Authorization = 'Bearer ' + app.token

  let res
  try {
    res = await fetch(BASE + url + buildQuery(params), {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
  } catch (e) {
    Message.error('网络错误，无法连接后端')
    throw e
  }

  if (res.status === 401) {
    app.logout()
    if (router.currentRoute.value.name !== 'login') router.replace('/login')
    throw new Error('未登录或登录已过期')
  }

  let json
  try {
    json = await res.json()
  } catch {
    throw new Error('响应解析失败')
  }

  if (json.code !== 0) {
    throw new Error(json.msg || '请求失败')
  }
  return json.data
}

export const http = {
  get: (url, params) => request('GET', url, { params }),
  post: (url, body, params) => request('POST', url, { body, params }),
  put: (url, body) => request('PUT', url, { body }),
  del: (url) => request('DELETE', url),
}
