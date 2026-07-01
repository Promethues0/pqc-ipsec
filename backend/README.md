# FLK 国密 IPSEC VPN 网关 · 管理后端 (mgmt-api)

「弗兰科信息 IPSEC VPN 网关 V4.0」管理控制台的后端。它是 **strongSwan(VICI) + VPP(数据面) + 操作系统** 的编排器/管理面，给 [Vue/Arco 前端](../ipsec-gateway-frontend) 提供 REST API。字段语义对齐反编译固件（strongSwan 6.0.0 swanctl + VPP 25.10 + GmSSL）。

## 设计要点

- **不是普通 CRUD**：真正跑隧道的是 charon/VPP，后端只负责*翻译配置→下发→查状态→鉴权→审计*。
- **配置真相源**：用户意图（策略/三员/证书/设置）存 SQLite；运行态（SA/流量/网卡）实时查驱动，**不缓存**避免漂移。
- **驱动可插拔**：默认 `mock` 驱动（纯内存，macOS 也能跑，无需 strongSwan/VPP）；设备上换 `real` 驱动（govici/govpp）。
- **零 CGO**：纯 Go（`modernc.org/sqlite`），单静态二进制，适合 appliance。仅一个外部依赖组。

## 架构

```
HTTP API (net/http, Go1.22 mux)
  ├─ auth   token(HMAC) + 三员 RBAC + 安全员二次校验
  ├─ audit  所有写操作落操作日志
  └─ drivers
       ├─ vici   IKE 控制面 (load-conn/initiate/list-sas)   ← 核心
       ├─ vpp    数据面 (路由/网卡/统计)
       └─ system 版本/HA/国密自检
  └─ store  SQLite (policies/admins/certs/cas/op_logs/settings)
```

## 运行

```bash
go build -o mgmt-api ./cmd/mgmt-api
./mgmt-api                      # 监听 :8088，首次启动自动建库+种子数据
```

默认账号（密码均 `admin123`）：
| 账号 | 角色 | 权限 |
|---|---|---|
| `admin` | 安全管理员 | 密钥/证书/用户/重置密码 |
| `sysadmin` | 系统管理员 | 策略/网络/路由/自检 |
| `auditor` | 审计管理员 | 只读日志 |

环境变量：`MGMT_ADDR`(:8088) `MGMT_DB`(mgmt.db) `MGMT_SECRET` `MGMT_DRIVER`(mock|real)

## API 速览

统一响应 `{"code":0,"data":...,"msg":"ok"}`；列表 `data={list,total}`；`code!=0` 为错误。鉴权用 `Authorization: Bearer <token>`。

```
POST   /api/auth/login                 登录 → {token,user}
GET    /api/auth/me  POST /logout
GET    /api/dashboard/overview|traffic  首页看板/流量

GET    /api/ipsec/policies              策略列表(?page&pageSize&keyword)
POST   /api/ipsec/policies              新建(系统管理员)→渲染conf→VICI load
PUT    /api/ipsec/policies/{id}         编辑    DELETE 删除
POST   /api/ipsec/reload               重载(load-all)
GET    /api/ipsec/sas                   安全联盟(实时, VICI list-sas)
GET    /api/ipsec/certs  POST  DELETE/{id}
GET    /api/ipsec/cas    POST  DELETE/{id}   第三方CA根证书(SM2)

GET    /api/admins                      三员列表(?name&role&status)
POST   /api/admins                      创建(安全管理员)
DELETE /api/admins/{id}
POST   /api/admins/{id}/reset-password  重置密码(需安全员二次校验, default模式返回新密码)

GET    /api/network/nics|routes         POST/DELETE routes
GET    /api/logs/{system|operation|ipsec}  ?page&pageSize + 过滤
GET    /api/maint/selfcheck  POST       国密自检
GET    /api/settings/version|ha|license
```

RBAC：写操作按角色拦截（`系统管理员`管配置、`安全管理员`管密钥/用户）。`/admins/{id}/reset-password` 额外要求调用者重输自身密码（三员二次校验）。

## 接入前端

前端目前用 `src/mock`。联调时新增一个 `src/api/http.js`（fetch + 注入 Bearer token + 解 `{code,data}`），把各页 `gen*()` 换成对应接口即可——字段名已与后端一一对应。CORS 已放开（开发用 `*`）。

## 上设备：切到真实驱动

驱动经 build tag 选择（`internal/drivers/build_{mock,real}.go`）：

- 默认（无 tag）= **mock**，纯内存，macOS/CI 可跑。
- `go build -tags real` = **real**：
  - `vici_real.go` —— govici 连 `/run/charon.vici`（list-sas/initiate/terminate）+ `swanctl.sh --load-all`。
  - `vpp_real.go` —— govpp statsclient 连 `/run/vpp/stats.sock` 取吞吐 + `vppctl` 包装网卡/路由/绑定。
  - `system_real.go` —— 白名单 exec `systemctl`/`ping`/`tail`/`keepalived` + `/proc` 指标采样。
- 交叉编译验证：`GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags real ./cmd/mgmt-api`（产静态 ELF）。
- 部署为 systemd 服务，与 `strongswan.service`/`vpp.service` 并列，需访问 `/run/charon.vici`、`/run/vpp/{api,stats}.sock`。
- ⚠️ 勿运行无 tag 的 `go mod tidy`（会删掉只在 real 下用的 govici/govpp 等）。

## 国密 TLS (TLCP)

管理 Web 支持 **国密 TLS(TLCP / GB-T 38636)**，两种部署：

- **方案 A（内置，纯 Go）**：`MGMT_TLS=tlcp ./mgmt-api` —— 后端经 `gotlcp`+`gmsm` 直接讲 TLCP，
  首次启动在 `MGMT_TLS_DIR`(默认 `certs/`) 自动生成自签 **SM2 双证书**（`sm2_sign.*` 签名 + `sm2_enc.*` 加密）。
  无 CGO，macOS/Linux 通用；握手已单测验证（`go test ./internal/gmtls`）。生产可替换为 CA 签发的 SM2 双证书。
- **方案 B（生产推荐）**：后端 `MGMT_TLS=off` 只监听 127.0.0.1，前面用固件自带 **Tongsuo(铜锁)** 编译的 nginx
  做 TLCP 终结器反代 —— 见 [`deploy/nginx-tongsuo.conf`](deploy/nginx-tongsuo.conf)（`enable_ntls` + `ssl_sign_certificate`/`ssl_enc_certificate`）。

## 高可用 (keepalived / VRRP)

- `POST /api/settings/ha/configure {mode,localIp,peerIp,vip}` —— real 驱动渲染 `/etc/keepalived/keepalived.conf`
  （VRRP 实例 + `chk_charon`/`chk_vpp` track_script）并 `systemctl restart keepalived`；配置存库。
- `POST /api/settings/ha/switch` —— 主备切换（reload keepalived）。
- `POST /api/settings/ha/sync` —— 手动全量同步：rsync `mgmt.db` + swanctl conf/证书 到对端并远端 `--load-all`，返回同步日志。
- `GET /api/settings/ha` —— 合并库内配置(mode/vip) + 驱动实时节点状态。
- 前端高可用向导(选择模式→添加对端备机→数据同步) 与 切换/手动同步 已接通；均限 `系统管理员`。

## 审计日志防篡改 (HMAC-SM3 链)

操作日志为**防篡改哈希链**：每条 `hmac_i = HMAC-SM3(key, hmac_{i-1} ‖ ts ‖ user ‖ content ‖ ip ‖ level)`，
任何对历史记录的**篡改 / 删除 / 重排**都会使链断裂、可被检出。

- 写入：`store.AddOpLog` 取上一条 MAC 计算本条 MAC（`auditMu` 串行化）。密钥 `MGMT_AUDIT_KEY`（生产应放密码卡/HSM）。
- 校验：`GET /api/logs/audit/verify` → `{ok,total,brokenId,detail}`，重算整链并定位首个被破坏的记录。
- 操作日志列表返回每条 12 位 SM3 指纹；前端「操作日志」页有「校验完整性」按钮 + 结果横幅。
- 验证：单测 `go test ./internal/store`（完整 / 篡改 id=3 / 删除断在 id=4 均覆盖）；实测直接改 SQLite 行后 verify 报 `brokenId`。

## 安全 / 等保 / 国密 待办（生产化）

- 密码哈希换 bcrypt/scrypt（当前是 stdlib 盐渍 SHA-256 拉伸，仅骨架用）。
- 审计密钥进密码卡/HSM；Ukey/PKCS#11 登录；登录失败锁定/超时。
- TLCP 客户端双向认证（要求客户端 SM2 证书）；HA 可控切换（priority 调整而非自然抢占）。
