# 烛龙 IPSEC VPN 网关 · 后量子（PQC）集成方案

> 在国密（SM2 证书 / SM4 / SM3）栈之上，按标准方式引入后量子密钥交换 ML-KEM，
> 采用 **经典 DH + ML-KEM 混合**（非纯 PQC），抵御「现在截获、将来量子解密」(HNDL) 威胁。
> 设计经联网核对 strongSwan 官方文档 / RFC 后定稿。

## 1. 结论（一句话）

升级控制面到 **strongSwan 6.x**，用其原生 **`ml` 插件**做 ML-KEM，按 **RFC 9370 多密钥交换** 在 IKE 提议串里以「追加 KE 段」(`ke1_mlkem768`) 把 **经典 DH/SM2-DH + ML-KEM** 混合，大公钥经 **RFC 9242 IKE_INTERMEDIATE** 承载；**ESP 对称仍 SM4/AES 不变，VPP 数据面吞吐不受影响**；把烛龙现有 8 点 SM2 证书认证补丁从 5.9.13 前移植到 6.x，PQC 与国密各占独立 transform 槽位、互不抢占。

## 2. 版本决策：为什么必须上 strongSwan 6.x

| 能力 | 引入版本 | 说明 |
|---|---|---|
| ML-KEM (FIPS 203) 原生 `ml` 插件 | **6.0.0**（2024-12-03） | 内置 Module-Lattice，自带 ML-KEM-512/768/1024，无需外部库 |
| RFC 9370 多密钥交换（`keX_` 追加 KE） | 6.0.x | 混合协商框架 |
| RFC 9242 IKE_INTERMEDIATE | 6.0.x | 在 IKE_SA_INIT 与 IKE_AUTH 之间传 PQC 大载荷 |

烛龙现栈是 **5.9.13 + SM2 补丁**，其内核**没有 IKE_INTERMEDIATE 交换框架**，无法用标准方式承载 ML-KEM 的大公钥(~1184B)/密文(~1088B)。留在 5.9.x 只能走 `oqs`/liboqs 的非标准 draft 路径，长期不可维护。→ **升 6.x 是必选项**。

## 3. ML-KEM 后端：插件与编译

- **首选：原生 `ml` 插件**（`./configure --enable-ml`）—— libstrongswan 内置，无外部依赖，最适配 appliance。
- 备选后端：`--enable-openssl`（OpenSSL 3.5+ / AWS-LC 1.37.0+ 亦提供 ML-KEM）、`--enable-botan`（Botan 3.6.0+）、`--enable-wolfssl`（wolfSSL 5.7.4+）。
- 运行期 `strongswan.conf`：`charon { plugins { load = ... openssl ml kernel-vpp ... } }` —— **`ml` 与 `openssl` 同时加载**：国密 SM2/SM3/SM4 走 `openssl` 插件（挂 GmSSL libcrypto.1.1），ML-KEM 走原生 `ml`，二者各司其职、不争后端。

## 4. 提议串语法（RFC 9370 混合）

格式：`enc-integ[-prf]-dh-ke1_mlkemXXX`（IKE）；`keX_` 前缀 X=1..7，最多 1 主 KE + 7 追加。

| 场景 | 提议串 |
|---|---|
| **国密混合（推荐）** | `sm4-sm3-prfsm3-ecp256-ke1_mlkem768` |
| 国密更高强度 | `sm4-sm3-prfsm3-modp3072-ke1_mlkem1024` |
| 标准混合（AES 侧） | `aes256-sha384-prfsha384-ecp384-ke1_mlkem1024` |
| ESP（对称不变；PFS 时追加 KE） | `sm4cbc-sm3_256` 或 `sm4-sm3-ecp256-ke1_mlkem768` |

> 关键：PQC 只是 IKE 提议里多一个 transform 槽位，与 sm4/sm3/sm2 各自独立协商，互不抢占。

## 5. 与国密栈共存（补丁基本不冲突）

烛龙 8 点 SM2 补丁全在**对称算法注册链**（SM4/SM3 枚举/名称表/openssl_crypter/PRF/内核 XFRM 名映射）和 **SM2 签名认证链**（签名方案枚举/OID 子树/签验桥接/哈希协商绕行）；ML-KEM 是**独立的 KE transform**，落在另一条代码路径（`ml` 插件 + RFC 9370 框架），与补丁触及的文件几乎不重叠。IKE_SA 内二者正交：**SM2 管身份认证，ML-KEM 管抗量子密钥协商**。

## 6. 5.9.13 → 6.x 迁移要点（分层降风险）

1. **逐点对齐源码偏移**：对称链 `crypter.c/signer.c/hasher.c/prf.c` 名称表、`openssl_crypter.c` 的 SM4 分支、`openssl_plugin.c` 特征表、`kernel_netlink_ipsec.c` 的 XFRM 名映射；认证链 `public_key.h/.c` 签名方案枚举、`asn1/oid.txt` + OID 生成脚本（重生成 `oid.c/oid.h`）、SM2 签验桥接与 EC→SM2 类型强制、SM3 哈希协商绕行开关。
2. **私有编号空间核对**：6.x 重构了 proposal/transform 解析与 keymat；私有使用的 SM4 transform id、SM2-with-SM3 签名方案、vendor ID 需重新核对未与 ML-KEM/RFC 9370 新增枚举撞号。
3. **ABI 兼容**：验证 GmSSL libcrypto.1.1 与 6.x `openssl` 插件兼容（SM2 provider 陷阱）。
4. **全量回归基线**：`ESTABLISHED` + `SM4_CBC-128/HMAC_SM3_96` + `ip xfrm` enc cbc(sm4) + SM2 证书 sm2-with-sm3 + 跨站 ping 0%，再叠加 `ke1_mlkem768` 验证混合协商成功。
5. **落地顺序**：① 6.x 净版打通 ML-KEM 混合 → ② 叠加 SM2 补丁回归 → ③ 接 kernel-vpp/VPP。

## 7. 后端/前端落地（本仓库已实现）

- **后端** `internal/drivers/vici/vici.go`：`model.Policy` 新增 `PQCGroup`（`mlkem512|768|1024`）；`mlkemToken()` 做档位→令牌映射；`IKEProposal()` 在经典 DH 后追加 `ke1_<mlkem>`；`Validate()` 校验 PQC 强度档枚举 + **拒绝纯 PQC + 强制 IKEv2**（RFC 9242 仅 IKEv2）；PFS 时 ESP 提议同步追加 ML-KEM。
- **前端** `PolicyDrawer.vue`：新增「后量子（PQC）」分区（抗量子开关 + ML-KEM 强度档，锁定混合、自动切 IKEv2）+ IKE/ESP 提议串实时预览。

## 8. 风险与口径

- **互操作**：对端若不支持 RFC 9370/IKE_INTERMEDIATE（老网关/5.9.x），混合提议会协商失败 → 需保留无 PQC 提议作回退或按对端能力下发。
- **MTU/分片**：ML-KEM 大载荷可能触发 IP 分片，需复核 IKE 分片与 NAT-T 路径。
- **合规口径**：ML-KEM 是 NIST/FIPS 203（非国密）；商密合规场景下 **PQC 仅作密钥交换增强（混合）**，认证与对称仍国密——「**国密为本、PQC 为抗量子增量**」。
- **纯 PQC 禁用**：一旦 ML-KEM 被攻破即全失，违背混合原则 → Validate/UI 双重禁止纯 PQC。

## 9. 引用

RFC 9370（IKEv2 多密钥交换）· RFC 9242（IKE_INTERMEDIATE）· FIPS 203（ML-KEM）· RFC 7296（IKEv2）· RFC 7427（IKEv2 签名认证）· GM/T 0022（IPSec VPN，国密侧）。
