#!/bin/bash
# 烛龙 IPSEC VPN 网关 · 管理后端 安装脚本
# 用法：解包后在包目录内执行  sudo ./deploy/install.sh   （或在 deploy/ 内 sudo ./install.sh）
set -e

GREEN='\033[0;32m'; YELLOW='\033[1;33m'; RED='\033[0;31m'; NC='\033[0m'
info() { echo -e "${GREEN}[INFO]${NC} $1"; }
warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
err()  { echo -e "${RED}[ERROR]${NC} $1"; }

# 包根目录 = 本脚本所在 deploy/ 的上一级
DEPLOY_DIR="$(cd "$(dirname "$0")" && pwd)"
PKG_DIR="$(cd "$DEPLOY_DIR/.." && pwd)"
INSTALL_DIR="/usr/local/zhulong"
SYSTEMD_DIR="/etc/systemd/system"
SERVICE="zhulong-ipsec-gw"
LOG_DIR="/data/vpn/logs/vpn"
ENV_FILE="$INSTALL_DIR/zhulong.env"

[ "$EUID" -ne 0 ] && { err "请使用 root 运行"; exit 1; }

info "安装目录: $INSTALL_DIR"
mkdir -p "$INSTALL_DIR/bin" "$INSTALL_DIR/certs" "$LOG_DIR"

# 1) 拷贝二进制 + 前端 + 部署文件
install -m 0755 "$PKG_DIR/bin/mgmt-api" "$INSTALL_DIR/bin/mgmt-api"
rm -rf "$INSTALL_DIR/dist" && cp -r "$PKG_DIR/dist" "$INSTALL_DIR/dist"
cp "$DEPLOY_DIR/nginx-tongsuo.conf" "$INSTALL_DIR/" 2>/dev/null || true
mkdir -p "$INSTALL_DIR/docs" && cp -r "$PKG_DIR/docs/." "$INSTALL_DIR/docs/" 2>/dev/null || true
info "已部署二进制与前端静态资源"

# 2) 生成环境文件（首次安装才生成，避免覆盖已有密钥/配置）
if [ ! -f "$ENV_FILE" ]; then
    SECRET=$(head -c 24 /dev/urandom | base64 | tr -d '/+=' | head -c 32)
    AUDIT=$(head -c 24 /dev/urandom | base64 | tr -d '/+=' | head -c 32)
    cat > "$ENV_FILE" <<EOF
# 烛龙 IPSEC VPN 网关 管理后端运行配置（首次安装自动生成，密钥已随机化）
MGMT_ADDR=:8088
MGMT_DB=$INSTALL_DIR/zhulong.db
MGMT_WEB=$INSTALL_DIR/dist
MGMT_TLS=off
MGMT_TLS_DIR=$INSTALL_DIR/certs
MGMT_SECRET=$SECRET
MGMT_AUDIT_KEY=$AUDIT
EOF
    chmod 600 "$ENV_FILE"
    info "已生成 $ENV_FILE（JWT/审计密钥已随机化）"
else
    warn "$ENV_FILE 已存在，保留原配置"
fi

# 3) 安装 systemd 服务
cp "$DEPLOY_DIR/$SERVICE.service" "$SYSTEMD_DIR/$SERVICE.service"
systemctl daemon-reload
systemctl enable "$SERVICE" >/dev/null 2>&1
systemctl restart "$SERVICE"
sleep 1

# 4) 健康检查
PORT=$(awk -F: '/^MGMT_ADDR=/{print $NF}' "$ENV_FILE")
if curl -fsS "http://127.0.0.1:${PORT:-8088}/api/health" >/dev/null 2>&1; then
    info "服务启动成功 ✓"
else
    warn "健康检查未通过，请查看日志: journalctl -u $SERVICE -n 50"
fi

echo
info "=============================================="
info " 烛龙 IPSEC VPN 网关 管理后端安装完成"
info "  访问:  http://<本机IP>:${PORT:-8088}"
info "  账号:  admin / admin123  (安全管理员)"
info "         sysadmin / auditor 同密码（请尽快改密）"
info "  日志:  journalctl -u $SERVICE -f"
info "  开启国密TLS: 改 $ENV_FILE 的 MGMT_TLS=tlcp 后 systemctl restart $SERVICE"
info "  或用 Tongsuo nginx 反代(方案B): 见 $INSTALL_DIR/nginx-tongsuo.conf"
info "=============================================="
