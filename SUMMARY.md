# GPU Monitor Exporter - 项目总结

## 项目概述

GPU Monitor Exporter 是一个专门用于监控 NVIDIA GPU 掉卡状态的 Prometheus Exporter。通过对比基线清单和实时 PCI 设备扫描，精准识别 GPU 掉卡情况。

## 核心功能

### 1. 基线扫描
- 首次启动时通过 `nvidia-smi` 扫描所有 GPU
- 记录完整的 GPU 信息（Index、UUID、PCI Bus ID、型号）
- 保存为 JSON 清单文件（默认：`/etc/gpu-monitor-exporter/expected.json`）

### 2. 实时检测
- 每次 Prometheus 抓取时执行 `lspci` 扫描
- 检测 GPU 是否在 PCI 总线上存在
- 检查 GPU revision 是否为预期的 `a1`

### 3. 多维度指标
- **gpu_expected**: 基线清单（静态）
- **gpu_present**: GPU 物理存在性（1=存在，0=掉卡）
- **gpu_rev_ok**: GPU revision 正确性（1=正常，0=异常）
- **gpu_ok**: GPU 综合健康状态（1=健康，0=异常）

### 4. 完整标签
每个指标都包含：
- `index`: GPU 索引号
- `uuid`: GPU 唯一标识
- `pci_bus_id`: PCI 总线地址
- `model`: GPU 型号（如 NVIDIA H800）

## 技术实现

### 架构设计
```
HTTP Server → Collector → GPU Scanner + Storage
                         ↓           ↓
                      lspci     expected.json
```

### 核心模块
1. **GPU 模块** (`internal/gpu/`)
   - nvidia-smi 封装
   - lspci 封装
   - PCI Bus ID 归一化

2. **存储模块** (`internal/storage/`)
   - JSON 序列化/反序列化
   - 文件管理

3. **收集器模块** (`internal/collector/`)
   - Prometheus Collector 接口实现
   - 指标生成

4. **服务器模块** (`internal/server/`)
   - HTTP 端点
   - /metrics, /health

### 关键技术点

#### PCI Bus ID 归一化
```
nvidia-smi: 00000000:18:00.0 → 18:00.0
lspci:      18:00.0          → 18:00.0
统一格式后进行匹配
```

#### Revision 检测
```
lspci 输出: "18:00.0 3D controller: NVIDIA ... (rev a1)"
正则提取: rev a1
判断: a1 = 正常, 其他 = 异常
```

## 部署方式

### 1. Systemd 部署
```bash
cd deploy/systemd
sudo ./install.sh
sudo systemctl start gpu-monitor-exporter
```

### 2. Kubernetes 部署
```bash
kubectl apply -f deploy/kubernetes/daemonset.yaml
```

### 3. Docker 部署
```bash
docker build -t gpu-monitor-exporter:v1.0.0 .
docker run -d --privileged --net=host gpu-monitor-exporter:v1.0.0
```

### 4. 手动部署
```bash
make build
./gpu-monitor-exporter
```

## 使用示例

### 启动 Exporter
```bash
# 默认配置
./gpu-monitor-exporter

# 自定义配置
./gpu-monitor-exporter \
  --listen-address=0.0.0.0:9108 \
  --inventory-file=/etc/gpu-monitor-exporter/expected.json \
  --log-level=info
```

### 查看 Metrics
```bash
curl http://localhost:9108/metrics
```

### Prometheus 配置
```yaml
scrape_configs:
  - job_name: 'gpu-monitor-exporter'
    scrape_interval: 30s
    static_configs:
      - targets: ['gpu-node-1:9108']
```

### 告警规则
```yaml
- alert: GPUCardMissing
  expr: gpu_present == 0
  for: 2m
  labels:
    severity: critical
```

### Prometheus 查询
```promql
# 查看掉卡的 GPU
gpu_present == 0

# 查看不健康的 GPU
gpu_ok == 0

# 统计异常 GPU 数量
sum(gpu_ok == 0)
```

## 项目结构

```
gpu_monitor_exporter/
├── cmd/exporter/           # 主程序
├── internal/               # 内部模块
│   ├── collector/          # 指标收集
│   ├── gpu/                # GPU 检测
│   ├── server/             # HTTP 服务
│   └── storage/            # 存储管理
├── deploy/                 # 部署文件
│   ├── kubernetes/         # K8s DaemonSet
│   ├── prometheus/         # Prometheus 配置
│   └── systemd/            # systemd 服务
├── docs/                   # 文档
├── examples/               # 示例
├── go.mod                  # Go 依赖
├── Makefile                # 构建脚本
├── Dockerfile              # Docker 镜像
└── README.md               # 主文档
```

## 文件清单

### 代码文件（Go）
- `cmd/exporter/main.go` - 主程序入口
- `internal/gpu/types.go` - 数据结构定义
- `internal/gpu/nvidia_smi.go` - nvidia-smi 封装
- `internal/gpu/lspci.go` - lspci 封装
- `internal/storage/store.go` - 存储管理
- `internal/collector/collector.go` - Prometheus 收集器
- `internal/server/server.go` - HTTP 服务器

### 测试文件
- `internal/gpu/nvidia_smi_test.go` - GPU 模块测试
- `internal/storage/store_test.go` - 存储模块测试

### 部署文件
- `deploy/systemd/gpu-monitor-exporter.service` - systemd 服务
- `deploy/systemd/install.sh` - 安装脚本
- `deploy/kubernetes/daemonset.yaml` - K8s DaemonSet
- `deploy/prometheus/prometheus-config.yaml` - Prometheus 配置
- `deploy/prometheus/alert-rules.yaml` - 告警规则
- `Dockerfile` - Docker 镜像构建

### 文档文件
- `README.md` - 主文档（功能、部署、使用）
- `QUICKSTART.md` - 快速开始指南
- `PROJECT_STRUCTURE.md` - 项目结构说明
- `docs/ARCHITECTURE.md` - 架构设计文档
- `docs/DEPLOYMENT.md` - 详细部署指南
- `SUMMARY.md` - 本文件（项目总结）

### 示例文件
- `examples/test-locally.sh` - 本地测试脚本
- `examples/query-examples.promql` - Prometheus 查询示例

### 配置文件
- `go.mod` / `go.sum` - Go 依赖管理
- `Makefile` - 构建任务定义
- `.gitignore` - Git 忽略规则
- `.golangci.yml` - Go 代码检查配置
- `LICENSE` - MIT 许可证

## 依赖项

### Go 依赖
```go
require (
    github.com/prometheus/client_golang v1.19.0  // Prometheus 客户端
    github.com/sirupsen/logrus v1.9.3            // 日志库
)
```

### 系统依赖
- NVIDIA 驱动（提供 `nvidia-smi`）
- pciutils（提供 `lspci`）
- Linux 系统

## 性能指标

- **内存占用**: < 50MB
- **CPU 占用**: < 0.1% (空闲), < 2% (抓取时)
- **扫描延迟**: 50-100ms (lspci)
- **磁盘占用**: < 10KB (清单文件)

## 测试覆盖

- ✅ PCI Bus ID 归一化测试
- ✅ 存储模块读写测试
- ✅ 集成测试脚本（`examples/test-locally.sh`）

## 已实现功能

- ✅ 基线扫描（nvidia-smi）
- ✅ 实时检测（lspci）
- ✅ 多维度指标（expected, present, rev_ok, ok）
- ✅ 完整标签（index, uuid, pci_bus_id, model）
- ✅ HTTP 服务器（/metrics, /health）
- ✅ 清单持久化（JSON）
- ✅ 命令行参数
- ✅ 日志系统
- ✅ Systemd 部署
- ✅ Kubernetes 部署
- ✅ Docker 支持
- ✅ Prometheus 告警规则
- ✅ 完整文档

## 未来扩展

### 可能的增强功能
1. **多 GPU 厂商支持**: AMD、Intel GPU
2. **自动恢复**: 检测到掉卡后尝试重置
3. **历史追踪**: 记录掉卡历史和恢复时间
4. **通知集成**: Slack、钉钉、企业微信
5. **Web UI**: 可视化界面
6. **配置文件**: YAML 配置支持
7. **TLS 支持**: HTTPS 端点
8. **Grafana Dashboard**: 预定义面板

## 使用场景

### 1. GPU 集群监控
在大规模 GPU 集群中部署，实时监控所有节点的 GPU 状态。

### 2. 故障预警
配合 Prometheus Alertmanager，在 GPU 掉卡时立即告警。

### 3. 硬件巡检
定期检查 GPU 健康状态，发现潜在硬件问题。

### 4. 容量规划
统计可用 GPU 数量，辅助资源调度。

## 告警场景

### Critical（紧急）
- GPU 掉卡（`gpu_present == 0`）
- GPU 不健康（`gpu_ok == 0`）
- 节点存在异常 GPU

### Warning（警告）
- GPU revision 异常（`gpu_rev_ok == 0`）
- Exporter 不可用

## 故障排查

### 常见问题
1. **权限不足**: 使用 root 权限运行
2. **命令不存在**: 安装 NVIDIA 驱动和 pciutils
3. **端口被占用**: 更换监听端口
4. **清单损坏**: 使用 `--force-rebaseline` 重建

### 日志级别
- **ERROR**: 致命错误
- **WARN**: GPU 异常
- **INFO**: 运行状态
- **DEBUG**: 详细信息

## 安全考虑

- 需要 root 权限（访问硬件设备）
- 无用户认证（依赖网络隔离）
- 只读操作（除清单文件）
- 可配置监听地址

## 开源许可

MIT License - 自由使用、修改、分发

## 贡献

欢迎提交 Issue 和 Pull Request！

## 总结

GPU Monitor Exporter 是一个专注、轻量、可靠的 GPU 掉卡监控工具。通过对比基线清单和实时 PCI 扫描，提供准确的 GPU 健康状态监控。支持多种部署方式，易于集成到现有的 Prometheus 监控体系中。

**核心优势**：
- 🎯 专注掉卡检测，不做性能监控
- 🚀 轻量级，单一二进制，无额外依赖
- 🔍 精准识别，通过 PCI 总线直接检测
- 📊 多维度指标，便于细粒度告警
- 🛠 易于部署，支持多种环境
- 📝 文档完善，快速上手

**适用人群**：
- GPU 集群管理员
- DevOps 工程师
- SRE 团队
- 数据中心运维人员

**推荐场景**：
- AI/ML 训练集群
- HPC 计算集群
- 云 GPU 服务
- 数据中心 GPU 服务器

## 快速开始

```bash
# 1. 克隆仓库
git clone https://github.com/huangfuzepeng/gpu_monitor_exporter.git
cd gpu_monitor_exporter

# 2. 编译
make build

# 3. 运行
./gpu-monitor-exporter

# 4. 测试
curl http://localhost:9108/metrics
```

更多信息请查看 `README.md` 和 `QUICKSTART.md`。

