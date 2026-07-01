#!/bin/bash
# 烛龙 IPSEC VPN 网关 · 管理后端 卸载脚本。 用法: sudo ./uninstall.sh [--purge]
# 默认保留数据(zhulong.db/证书/配置)；--purge 一并删除。
set -e
INSTALL_DIR="/usr/local/zhulong"
SERVICE="zhulong-ipsec-gw"
[ "$EUID" -ne 0 ] && { echo "请使用 root 运行"; exit 1; }

systemctl stop "$SERVICE" 2>/dev/null || true
systemctl disable "$SERVICE" 2>/dev/null || true
rm -f "/etc/systemd/system/$SERVICE.service"
systemctl daemon-reload

if [ "$1" = "--purge" ]; then
    rm -rf "$INSTALL_DIR"
    echo "已卸载并清除全部数据: $INSTALL_DIR"
else
    rm -rf "$INSTALL_DIR/bin" "$INSTALL_DIR/dist" "$INSTALL_DIR/docs"
    echo "已卸载（保留 zhulong.db / certs / zhulong.env）。彻底清除请加 --purge"
fi
