# 烛龙 IPSEC VPN 网关 · 发布包

> 国密 IPSEC VPN 安全网关 · strongSwan 6.x(国密 SM2/SM4/SM3 补丁) + VPP 数据面 + 后量子 ML-KEM 混合密钥交换
> 型号 **ZL-IPSEC-G10** · 版本 **V1.0** · 构建日期 **2026-06-15**

本包是「烛龙 IPSEC VPN 网关」的**管理面后端 + Web 控制台**部署包，面向 Linux x86-64 真机/裸金属。
数据面（charon/VPP 隧道转发）由设备自带，本包只负责管理面（配置编排、状态查询、鉴权、审计、Web UI）。

## 包内容

```
zhulong-ipsec-gw-release-20260615/
├── bin/mgmt-api                 # 管理后端（Linux x86-64 静态 ELF，-tags real，govici+govpp）
├── dist/                        # Web 控制台前端（Vue3 + Arco，黏土橙暖色系）
├── deploy/
│   ├── install.sh               # 一键安装（systemd + 健康检查 + 随机密钥）
│   ├── uninstall.sh             # 卸载（默认保留数据，--purge 彻底清除）
│   ├── zhulong-ipsec-gw.service # systemd 单元
│   └── nginx-tongsuo.conf       # 生产方案 B：Tongsuo nginx 国密 TLCP 终结反代
├── docs/
│   ├── 烛龙-IPSEC-PQC后量子集成方案.md      # ML-KEM 混合(RFC 9370/9242)集成方案
│   └── 烛龙-IPSEC-10Gbps性能与资源规格.md   # AES/SM4 达 10Gbps 的资源诉求与调优
└── README.md
```

## 安装

```bash
tar xzf zhulong-ipsec-gw-release-20260615.tar.gz
cd zhulong-ipsec-gw-release-20260615
sudo ./deploy/install.sh
```

安装到 `/usr/local/zhulong`，注册 systemd 服务 `zhulong-ipsec-gw`，监听 `:8088`。
首次安装自动生成 `zhulong.env`（JWT/审计密钥随机化，权限 600）。

- 访问：`http://<本机IP>:8088`
- 默认账号（三员分立，**请尽快改密**）：
  - `admin` / `admin123` — 安全管理员（密钥、证书、口令策略）
  - `sysadmin` / `admin123` — 系统管理员（策略、网络、运维）
  - `auditor` / `admin123` — 审计管理员（只读日志/审计链校验）

## 国密 TLS(TLCP) 两种方式

- **方式一（内置）**：改 `zhulong.env` 的 `MGMT_TLS=tlcp`，重启服务；后端首启在 `certs/` 自动生成 SM2 双证书（签名+加密），直接讲 TLCP。
- **方式二（方案B，推荐生产）**：用 Tongsuo 编译的 nginx 按 `nginx-tongsuo.conf` 反代，后端保持 `MGMT_TLS=off` 只听 127.0.0.1。

## 四项能力（对齐烛龙）

1. **国密 strongSwan**：IKE/ESP 提议渲染 SM4/SM3 国密令牌 + SM2 证书认证（certs/cacerts）；`Validate` 防注入 + 算法白名单。
2. **后量子 PQC**：RFC 9370 混合（经典 DH + ML-KEM），提议串 `…-ke1_mlkem{512,768,1024}`，**强制 IKEv2、拒绝纯 PQC**；详见 docs/PQC 方案。
3. **10Gbps 真机**：AES 走 VPP `crypto_native`；SM4 走 `crypto_ipsecmb`(GFNI)；三档资源表 + 调优 + 验证法见 docs/10Gbps 规格。
4. **三员分立 + 审计防篡改**：等保/商密三员 RBAC + 操作日志 HMAC-SM3 哈希链（控制台「校验完整性」可定位被篡改记录）。

## 卸载

```bash
sudo ./deploy/uninstall.sh           # 保留 zhulong.db / certs / zhulong.env
sudo ./deploy/uninstall.sh --purge   # 彻底清除 /usr/local/zhulong
```

## 生产化待办（部署前确认）

- 控制面升级 strongSwan **6.x** 并前移 SM2 国密补丁、加载原生 `ml` 插件（PQC 真机协商）。
- SM4 达 10G 需把 VPP `crypto_ipsecmb`(GFNI) 编入并启用（`crypto_native` 无 SM4）。
- 口令哈希换 bcrypt、审计密钥入密码卡/HSM、Ukey/PKCS#11、TLCP 双向认证。
- 真机需裸金属或 SR-IOV 直通网卡 + 大页（普通云 VM 不可达 10G）。
