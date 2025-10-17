#!/bin/bash
set -e

echo "=== GPU Monitor Exporter 安装脚本 ==="

# 检查是否为 root
if [ "$EUID" -ne 0 ]; then 
    echo "请使用 root 权限运行此脚本"
    exit 1
fi

# 检查依赖
echo "检查依赖..."
if ! command -v nvidia-smi &> /dev/null; then
    echo "警告: nvidia-smi 未找到，请确保已安装 NVIDIA 驱动"
fi

if ! command -v lspci &> /dev/null; then
    echo "错误: lspci 未找到，请安装 pciutils"
    exit 1
fi

# 编译二进制文件
echo "编译二进制文件..."
cd "$(dirname "$0")/../.."
make build

# 安装二进制文件
echo "安装二进制文件到 /usr/local/bin/..."
install -m 755 gpu-monitor-exporter /usr/local/bin/gpu-monitor-exporter

# 创建配置目录
echo "创建配置目录..."
mkdir -p /etc/gpu-monitor-exporter

# 安装 systemd 服务
echo "安装 systemd 服务..."
cp deploy/systemd/gpu-monitor-exporter.service /etc/systemd/system/
systemctl daemon-reload

# 生成基线清单
echo "生成 GPU 基线清单..."
/usr/local/bin/gpu-monitor-exporter --force-rebaseline &
sleep 3
pkill -f gpu-monitor-exporter || true

echo ""
echo "=== 安装完成 ==="
echo "启动服务: systemctl start gpu-monitor-exporter"
echo "开机自启: systemctl enable gpu-monitor-exporter"
echo "查看状态: systemctl status gpu-monitor-exporter"
echo "查看日志: journalctl -u gpu-monitor-exporter -f"

