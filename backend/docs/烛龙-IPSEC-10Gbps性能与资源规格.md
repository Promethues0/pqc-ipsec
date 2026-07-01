# 烛龙 IPSEC VPN 网关 · 10Gbps 真机性能与资源规格（AES + SM4）

> 目标：真机部署达到 **10Gbps IPsec 吞吐**，AES 与 SM4 两类加密均给出可达资源条件。
> 数据面 = VPP v25.10 + DPDK；控制面 = 烛龙国密 strongSwan（经 kernel-vpp 下发 SA）。
> 数字经联网核对公开 VPP/IPsec 基准，均以 **1400/1518B 大包**为前提。

## 1. 核心结论

- **AES 很轻松**：VPP `crypto_native`（AES-NI/VAES，自动探测）单核就有 8–16+ Gbps，**2–3 个 worker 核**稳过 10G。
- **难点全在 SM4**：经反编译固件 + 本次核对印证 —— **VPP v25.10 的 `crypto_native` 根本不实现 SM4/SM3**（`vppinfra/crypto` 目录只有 aes/aes_gcm/ghash/sha2/poly1305，无 `sm4.h`/`sm3.h`）。SM4 只能走两条路：
  1. **`crypto_ipsecmb`**（Intel IPsec-MB，GFNI 多缓冲，已支持 SM4-GCM/CTR/CBC）——**做 SM4 到 10G 的现实主力**；
  2. `crypto_openssl` 链 GmSSL（固件现状，单缓冲，吞吐取决于 GmSSL 是否带 GFNI/AVX-512 优化）。
- **「固件默认禁 ipsecmb」要分算法重评**：对 AES 维持 `crypto_native`（禁 ipsecmb）是对的；**只有为 SM4 才需把 ipsecmb 编译/启用回来**（native 没有 SM4，ipsecmb 反而是该栈内 SM4 最快的可用实现）。
- **关键纠误**：SM4-NI 快指令**只在客户端 CPU**（Arrow Lake-S / Lunar Lake），当代服务器 Xeon（Ice Lake SP / SPR / EMR / GNR / SRF）**全都没有 SM4-NI**；服务器侧 SM4 加速实质是 **GFNI + AVX-512 向量化**（Ice Lake SP 起具备）。

## 2. AES vs SM4：为什么 SM4 需要更多核

1. **指令层**：AES 有 AES-NI + VAES 双重加速（VAES 一指令并行 4×128-bit 块）；SM4 服务器侧只有 GFNI+AVX-512 做 S-box 向量化。
2. **算法学层**：SM4 是 32 轮 Feistel（AES-128 仅 10 轮）。GFNI/AVX-512 下 SM4 并行模式（CTR/GCM）≈ **1.20–1.25 cycle/byte**；AES-GCM 在 VAES 下 ≈ **0.2–0.4 cpb** → 理想向量化 SM4-GCM 仍比 AES-GCM 慢 **约 3–5×/字节**。SM4-**CBC** 加密因串行依赖差到 ~32 cpb，**冲高吞吐务必用 SM4-GCM 而非 SM4-CBC**。
3. **实现层**：GmSSL 单缓冲 EVP 路径吃不满 GFNI 理论值，工程上把差距拉到 4–8×。
- **净效果**：达成同一 10G，**SM4-GCM 所需 worker 核约为 AES-256-GCM 的 3–5×**（ipsecmb GFNI 取下限 ~3×，GmSSL 单缓冲取上限 ~5–8×）。

## 3. 资源档位（三档，均含 AES-NI + VAES + AVX-512 + GFNI）

| 档位 | CPU | worker 核（AES / SM4） | 内存 | 网卡 | 大页 | AES-256-GCM | SM4-GCM |
|---|---|---|---|---|---|---|---|
| **入门 10G** | Xeon Silver/Gold **Ice Lake-SP+**（如 Gold 5418Y） | AES **2**；SM4 **8**(ipsecmb)/12(GmSSL) | 16–32GB | Intel **E810 25G** 单口 或 双 10G（net_ice/net_i40e），2 队列 | 2M×4096 或 1G×8 | 16–32 Gbps | 10–14 Gbps@8核 ipsecmb；8–11@12核 GmSSL |
| **标准（双向10G+冗余）** | Xeon Gold **SPR/EMR**（如 Gold 6438N） | AES **4**；SM4 **12–16** | 64GB DDR5 | **E810 100G** 或双 25G，RSS 4–8 队列/口 | 1G×16 | 40–64 Gbps | 18–30 Gbps@12–16核 ipsecmb |
| **高密度（>>10G/多隧道）** | Xeon Platinum **GNR**（6980P）或 SPR 双路；按需 QAT | AES **8–12**；SM4 **24–40** | 128–256GB，双 NUMA 各绑 | 双 E810 100G / CX-7 200G，每 NUMA 一张 | 1G×32+/NUMA | 100–400+ Gbps | 40–100 Gbps |

> 入门档 SM4 几乎无冗余、不建议跑生产峰值；标准档双向各 10G 有 ≥2× 余量。所有 worker 与 NIC、大页须**同 NUMA**。

## 4. VPP/DPDK 关键调优

- **绑核+NUMA 就近**：`cpu { main-core N corelist-workers ... }`；worker / NIC / hugepage 三者同 NUMA（与网卡 PCIe 同插槽），跨 NUMA 掉 20–40%。
- **RSS 多队列**：`num-rx-queues`/`num-tx-queues` = worker 数 + 开 RSS；**单 SA/单流无法多核并行**，必须多 SA/多流才能跨核扩展。
- **异步加密 `crypto_sw_scheduler`**：对软件 crypto（尤其 SM4 多缓冲）**必开**，攒批喂满 VAES/GFNI。
- **显式分流 handler**：AES 保持 `crypto_native`（默认最高优先级）；SM4 显式 `set crypto handler sm4-128-gcm ipsecmb`，避免落慢路径。
- **buffers**：高吞吐下 `buffers { buffers-per-numa 131072 }`（默认 16384 会丢包）。
- **大页/MTU**：1GB 大页降 TLB miss；物理口/隧道口 jumbo（MTU 9000），ESP 封装后避免分片。
- **核隔离**：`isolcpus + nohz_full + rcu_nocbs` 把 worker 核从内核调度隔离，关 C-state、performance governor。
- **单 SA 上限**：AES-GCM-128 单 SA ~31G，超过须拆多 SA；E810 可对 ESP SPI 做 RSS 保证入向也多核。

## 5. 吞吐验证方法

- **双节点对打**（勿在 DUT 本机产流，会抢核失真）。
- **iperf3 多流** `-P 16`（单流只压一个 worker，必测不出 10G+）；TCP 测有效吞吐、UDP 测转发上限看丢包/乱序。
- **TRex** 做线速无丢包(NDR/PDR)；注意 TRex 不加密，加密向单向测。
- **包长矩阵**：1400/1518B 测加密上界、IMIX 测真实业务、64B 测 pps 极限（10G@64B = 14.88Mpps，瓶颈在 pps 不在 crypto，须分列）。
- **AES vs SM4 同跑对照**：同硬件/包长/流数各测一轮，量化达 10G 所需 worker 核数与 SM4/AES 核效比。
- **监测面**：VPP `show run`（看 crypto 节点是否饱和）/`show errors`/`show hardware` + 烛龙后端 govpp stats（`/run/vpp/stats.sock` Δbytes→Mbps）交叉验证。

## 6. 前提与坑（caveats）

- **包长是头号变量**：上表默认 1400/1518B；IMIX 降 30–50%，64B 小包瓶颈转 pps、加核无用，须单列。
- **单流不并行**：单 SA/单流卡单核上限（AES 单 SA ~31G，SM4 更低）→ 10G+ 必须多 SA/多流 + RSS。
- **SM4 加速依赖编译**：ipsecmb 需编入 VPP 且版本含 SM4-GCM/CTR 多缓冲；走 GmSSL 须先 `openssl speed -evp sm4-gcm` 摸底（若 GmSSL 是标量实现，SM4 实测远低于上表）。
- **CBC 不如 GCM**：SM4-CBC 加密串行（~32 cpb）无法向量化，冲高吞吐用 SM4-GCM。
- **云上 VM 不可达**：普通 VM 无 DPDK 直通网卡/大页直控；10G IPsec 需**裸金属或 SR-IOV 直通 + 大页**。
- **ipsecmb 供应链**：为 SM4 引入 Intel IPsec-MB 需团队定调国密合规/供应链审查。QAT 对 SM4 支持随卡型/固件而异，小包下 PCIe 往返反而拖累，需实测。
- **控制面无关吞吐**：strongSwan/charon 只建 SA、不在数据路径；但大量隧道重协商会间接抢 CPU。

## 7. 烛龙推荐选型（10Gbps 双向，国密+AES 双栈）

> **标准档**：Xeon Gold SPR/EMR（含 GFNI/VAES）· 12–16 物理核（main 1 + AES/SM4 worker）· 64GB DDR5 ·
> Intel E810 100G（或双 25G）· VPP：AES→crypto_native、SM4→crypto_ipsecmb + crypto_sw_scheduler 常开 · 1GB 大页 · 隧道 MTU 9000。
> 此配置 AES-256-GCM 双向 10G 有 ≥4× 余量、SM4-GCM 双向 10G 有 ~1.5–2× 余量。
