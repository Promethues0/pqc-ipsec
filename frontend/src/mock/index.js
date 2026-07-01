// 统一 mock 数据源 —— 字段语义对齐反编译固件（strongSwan swanctl + VPP）

function pad(n) { return n < 10 ? '0' + n : '' + n }
export function fmtDate(d) {
  return `${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}
function daysAgo(n) {
  const d = new Date('2024-12-23T00:00:00')
  d.setDate(d.getDate() - n)
  return d
}

const PROTOS = ['SM4-SM3', 'SM4-SM3', 'AES128-SHA1', 'SM4-SM3']

// 策略配置（= swanctl connection / conf.d/*.conf）
export function genPolicies(n = 101) {
  const list = []
  for (let i = 1; i <= n; i++) {
    list.push({
      id: i,
      name: `policy${i}`,
      localAddr: '1.1.1.1',
      srcAddr: '192.169.0.1',
      srcMask: '123.123.123.123',
      peerAddr: '2.2.2.2',
      dstAddr: '192.169.0.1',
      dstMask: '255.255.255.0',
      auth: ['预共享密钥', '数字证书(RSA)', '数字证书(SM2)'][i % 3],
      ikeVersion: i % 2 ? 'V1' : 'V2',
      createdAt: fmtDate(daysAgo(i % 30)),
      enabled: i % 3 !== 0,
    })
  }
  return list
}

// 安全联盟（= status.sh 解析 swanctl --list-sas）
export function genSA(n = 101) {
  const list = []
  for (let i = 1; i <= n; i++) {
    list.push({
      id: i,
      name: `policy${(i % 5) + 1}`,
      localAddr: '1.1.1.1',
      peerAddr: '2.2.2.2',
      inBytes: `${(i * 3) % 120} Mb`,
      outBytes: `${(i * 2) % 120} Mb`,
      srcNet: '92.168.1.1/24',
      dstNet: '92.168.1.1/24',
      ike: i % 4 === 0 ? '—' : 'IKEv2',
      proto: PROTOS[i % PROTOS.length],
    })
  }
  return list
}

// IPSec 证书（= etc/swanctl/x509 + x509ca）
export function genCerts(n = 23) {
  const names = ['燕雨喜warty', '玩儿会更加狂热傲军的', 'SM2-本端签名证书', 'RSA-本端证书', '对端验签证书']
  const list = []
  for (let i = 1; i <= n; i++) {
    list.push({
      id: i,
      name: names[i % names.length] + (i > 5 ? i : ''),
      type: '签名',
      issuer: '烛龙',
      updatedAt: '2024/10/13 00:00',
      validity: '2024/11/21 00:00 至 2025/11/21 00:00',
    })
  }
  return list
}
export function genCACerts() {
  return [
    { id: 1, name: 'SM2 国密根CA', subject: 'CN=SM2_CA,O=烛龙', status: '有效' },
    { id: 2, name: 'RSA 根CA', subject: 'CN=RSA_CA,O=烛龙', status: '有效' },
    { id: 3, name: '好设计是诚实的', subject: 'CN=liubang,O=xxxxxx', status: '失效' },
  ]
}

// 三员管理员（系统/安全/审计）
export function genAdmins(n = 101) {
  const roles = ['系统管理员', '审计管理员', '安全管理员']
  const names = ['Inez Wolfe', 'Lina Vallez', 'Ralph Wilkins', 'Lois Bowman', 'George Rice', 'May Williams', 'Brian Brewer']
  const list = []
  for (let i = 1; i <= n; i++) {
    list.push({
      id: i,
      account: names[i % names.length],
      role: roles[i % 3],
      enabled: i % 7 !== 0,
      hasCert: i % 2 === 0,
      realName: ['鞋柏地', '达水和', '柏柏邦', '柏超'][i % 4],
      phone: '1' + (3000000000 + i * 137).toString().slice(0, 10),
      email: `user${i}@zhulong.local`,
      createdAt: '2020/' + pad((i % 12) + 1) + '/12',
    })
  }
  return list
}

// 网卡（= boot.cfg / vpp_set_ip.sh eth0/eth1）
export function genNics() {
  return [
    { id: 1, name: 'eth0', status: 'up', ipv4: '10.50.77.200', gw4: '10.50.77.1', ipv6: '2001:db8::8a2e:03', gw6: '2001:db8::1' },
    { id: 2, name: 'eth1', status: 'up', ipv4: '10.50.78.200', gw4: '10.50.78.1', ipv6: '2001:db8::8a2e:04', gw6: '2001:db8::1' },
    { id: 3, name: 'eth2', status: 'down', ipv4: '12.12.12.12', gw4: '12.12.12.1', ipv6: '—', gw6: '—' },
  ]
}

// 路由（= vpp_set_route.sh）
export function genRoutes(n = 12) {
  const list = []
  for (let i = 1; i <= n; i++) {
    list.push({
      id: i,
      dest: `11.${i}.0.0/24`,
      gateway: '10.50.91.' + (200 + (i % 20)),
      iface: i % 2 ? 'eth0' : 'eth1',
      type: i % 3 === 0 ? '直连' : '静态',
    })
  }
  return list
}

// 日志（系统/操作/IPSec）
export function genLogs(kind, n = 101) {
  const list = []
  const ipsecMsgs = ['阶段1隧道建立成功', '阶段2隧道建立成功', 'IKE_SA 协商成功', 'CHILD_SA 重协商', 'DPD 检测对端无响应']
  const sysMsgs = ['系统启动完成', 'VPP 服务已加载', 'charon 守护进程启动', '配置已重载', '检测到网卡 eth0 UP']
  const opMsgs = ['新建策略 policy1', '删除策略 policy3', '重载配置', '导入证书', '修改网卡 eth0 IP', '切换主备模式']
  for (let i = 1; i <= n; i++) {
    if (kind === 'ipsec') {
      list.push({ id: i, localIp: '192.168.1.1', dstIp: '1.1.1.1', content: ipsecMsgs[i % ipsecMsgs.length], time: '2024/12/23 00:00' })
    } else if (kind === 'operation') {
      list.push({ id: i, user: ['系统管理员', '安全管理员', '审计管理员'][i % 3], content: opMsgs[i % opMsgs.length], ip: '10.50.91.' + (i % 254), level: ['信息', '警告'][i % 2], time: fmtDate(daysAgo(i % 20)) })
    } else {
      list.push({ id: i, module: ['VPP', 'charon', 'kernel', 'system'][i % 4], content: sysMsgs[i % sysMsgs.length], level: ['INFO', 'WARN', 'ERROR'][i % 3], time: fmtDate(daysAgo(i % 20)) })
    }
  }
  return list
}

// 自检记录
export function genSelfCheck(n = 30) {
  const items = ['SM2 算法自检', 'SM3 算法自检', 'SM4 算法自检', '随机数检测', '密钥完整性校验', '固件完整性校验']
  const list = []
  for (let i = 1; i <= n; i++) {
    list.push({ id: i, item: items[i % items.length], result: i % 9 === 0 ? '异常' : '正常', time: fmtDate(daysAgo(i % 25)) })
  }
  return list
}

// 流量曲线（首页/监控）
export function genSeries(points = 48, base = 8, amp = 8) {
  const up = []
  const down = []
  const x = []
  for (let i = 0; i < points; i++) {
    const t = i / points
    up.push(+(base + amp * Math.abs(Math.sin(t * 6.5)) + (i % 5)).toFixed(1))
    down.push(+(base * 0.7 + amp * Math.abs(Math.cos(t * 5)) + (i % 4)).toFixed(1))
    const h = Math.floor((i / points) * 24)
    x.push(pad(h) + ':' + pad((i * 7) % 60))
  }
  return { x, up, down }
}
