# pqc-ipsec — 烛龙 IPSEC VPN 网关

后量子（PQC / ML-KEM 混合）+ 国密（SM4-CBC / HMAC-SM3）IPSEC VPN 网关。

- `backend/`  — Go 管理面（govici → strongSwan VICI；SQLite；JWT + argon2；登录节流/验证码；PQC 混合提议 + 国密套件渲染；HA/系统驱动）
- `frontend/` — Vue3 + Arco Design 管理控制台（策略/SA/证书/监控，PQC ML-KEM 分区 UI）

> 默认账号 `admin` / `sysadmin` / `auditor`，初始密码 `admin123`，安装后请立即修改。
> 生产 JWT 密钥经环境变量 `MGMT_SECRET` 覆盖；HA VRRP 口令经 `MGMT_HA_PASS` 覆盖。
