import { http } from './http'

export const authApi = {
  login: (username, password, captcha, captchaId) => http.post('/auth/login', { username, password, captcha, captchaId }),
  captcha: () => http.get('/auth/captcha'),
  me: () => http.get('/auth/me'),
  logout: () => http.post('/auth/logout'),
}

export const dashboardApi = {
  overview: () => http.get('/dashboard/overview'),
  traffic: () => http.get('/dashboard/traffic'),
}

// coerce string form fields → numbers expected by the Go Policy model
function toPolicyPayload(p) {
  const num = (v) => (v === '' || v == null ? 0 : Number(v))
  return {
    ...p,
    ikeLifetime: num(p.ikeLifetime),
    espLifetime: num(p.espLifetime),
    dpdDelay: num(p.dpdDelay),
    dpdTimeout: num(p.dpdTimeout),
  }
}

export const ipsecApi = {
  listPolicies: (params) => http.get('/ipsec/policies', params),
  createPolicy: (p) => http.post('/ipsec/policies', toPolicyPayload(p)),
  updatePolicy: (id, p) => http.put('/ipsec/policies/' + id, toPolicyPayload(p)),
  deletePolicy: (id) => http.del('/ipsec/policies/' + id),
  reload: () => http.post('/ipsec/reload'),
  listSAs: (params) => http.get('/ipsec/sas', params),
  listCerts: (params) => http.get('/ipsec/certs', params),
  importCert: (c) => http.post('/ipsec/certs', c),
  deleteCert: (id) => http.del('/ipsec/certs/' + id),
  listCAs: () => http.get('/ipsec/cas'),
  saveCA: (c) => http.post('/ipsec/cas', c),
  deleteCA: (id) => http.del('/ipsec/cas/' + id),
}

export const adminApi = {
  list: (params) => http.get('/admins', params),
  create: (a) => http.post('/admins', a),
  remove: (id) => http.del('/admins/' + id),
  resetPassword: (id, body) => http.post('/admins/' + id + '/reset-password', body),
}

export const networkApi = {
  nics: () => http.get('/network/nics'),
  routes: () => http.get('/network/routes'),
  addRoute: (r) => http.post('/network/routes', r),
  delRoute: (r) => {
    const q = new URLSearchParams({ id: r.id ?? '', dest: r.dest ?? '', gateway: r.gateway ?? '', iface: r.iface ?? '' })
    return http.del('/network/routes?' + q.toString())
  },
  bonds: () => http.get('/network/bonds'),
  addBond: (b) => http.post('/network/bonds', b),
  delBond: (name) => http.del('/network/bonds?name=' + encodeURIComponent(name)),
}

export const logApi = {
  list: (kind, params) => http.get('/logs/' + kind, params),
  verifyAudit: () => http.get('/logs/audit/verify'),
}

export const maintApi = {
  selfCheckRecords: (params) => http.get('/maint/selfcheck', params),
  runSelfCheck: () => http.post('/maint/selfcheck'),
  monitor: () => http.get('/maint/monitor'),
  ping: (host, count) => http.post('/maint/ping', { host, count }),
  portTest: (host, port) => http.post('/maint/port', { host, port }),
  debugLog: (module) => http.get('/maint/debug-log', { module }),
  action: (action) => http.post('/maint/action', { action }),
  updateInfo: () => http.get('/maint/update'),
  upgrade: () => http.post('/maint/upgrade'),
  backups: () => http.get('/maint/backups'),
  createBackup: (name) => http.post('/maint/backups', { name }),
  deleteBackup: (id) => http.del('/maint/backups/' + id),
}

export const settingsApi = {
  version: () => http.get('/settings/version'),
  ha: () => http.get('/settings/ha'),
  haConfigure: (body) => http.post('/settings/ha/configure', body),
  haSwitch: () => http.post('/settings/ha/switch'),
  haSync: () => http.post('/settings/ha/sync'),
  license: () => http.get('/settings/license'),
  get: (key) => http.get('/settings/' + key),
  put: (key, value) => http.put('/settings/' + key, value),
}
