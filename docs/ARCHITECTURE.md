# 架构设计文档

## 概述

GPU Monitor Exporter 是一个轻量级的 Prometheus Exporter，专门用于监控 NVIDIA GPU 掉卡状态。

## 系统架构

```
┌─────────────────────────────────────────────────────────┐
│                   Prometheus Server                      │
│                  (定期抓取 /metrics)                      │
└────────────────────────┬────────────────────────────────┘
                         │ HTTP GET /metrics
                         │ (每 30 秒)
                         ▼
┌─────────────────────────────────────────────────────────┐
│              GPU Monitor Exporter                        │
│  ┌───────────────────────────────────────────────────┐  │
│  │          HTTP Server (port 9108)                  │  │
│  │  - /metrics  (Prometheus 格式)                    │  │
│  │  - /health   (健康检查)                           │  │
│  └─────────────────────┬─────────────────────────────┘  │
│                        │                                 │
│  ┌─────────────────────▼─────────────────────────────┐  │
│  │           GPUCollector                            │  │
│  │  - 读取基线清单                                    │  │
│  │  - 扫描当前 PCI 设备                               │  │
│  │  - 对比生成指标                                    │  │
│  └────┬──────────────────────────┬──────────────────┘  │
│       │                          │                      │
│       ▼                          ▼                      │
│  ┌──────────┐            ┌──────────────┐              │
│  │  Storage │            │  GPU Scanner │              │
│  │  Module  │            │    Module    │              │
│  └──────────┘            └──────────────┘              │
└───────┬──────────────────────────┬──────────────────────┘
        │                          │
        ▼                          ▼
┌──────────────┐          ┌──────────────────┐
│expected.json │          │ System Commands  │
│  (基线清单)  │          │ - nvidia-smi     │
│              │          │ - lspci          │
└──────────────┘          └──────────────────┘
```

## 核心模块

### 1. GPU Scanner Module (`internal/gpu/`)

负责与系统命令交互，获取 GPU 信息。

#### nvidia_smi.go
- **功能**: 执行 `nvidia-smi` 命令获取完整 GPU 列表
- **输出**: ExpectedGPU 结构体数组
- **用途**: 仅在首次启动或强制重建基线时使用

```go
type ExpectedGPU struct {
    Index    string  // GPU 索引
    UUID     string  // GPU UUID
    PCIBusID string  // PCI 总线 ID
    Model    string  // GPU 型号
}
```

#### lspci.go
- **功能**: 执行 `lspci` 命令获取当前 PCI 设备列表
- **输出**: PCIDevice Map (key=busID, value=device info)
- **用途**: 每次 metrics 抓取时实时执行

```go
type PCIDevice struct {
    BusID    string  // PCI Bus ID (短格式)
    Revision string  // 设备 revision
}
```

#### 关键函数
- `ScanGPUsWithNvidiaSMI()`: 扫描 GPU 基线
- `ScanPCIDevices()`: 扫描当前 PCI 设备
- `NormalizePCIBusID()`: PCI Bus ID 格式归一化

### 2. Storage Module (`internal/storage/`)

管理基线清单的持久化存储。

#### 功能
- 检查清单文件是否存在
- 从 JSON 文件加载清单
- 保存清单到 JSON 文件
- 自动创建目录

#### 存储格式

```json
[
  {
    "index": "0",
    "uuid": "GPU-8da2eaff-02da-0958-43a0-622ba8a3fcd2",
    "pci_bus_id": "00000000:18:00.0",
    "model": "NVIDIA H800"
  },
  ...
]
```

### 3. Collector Module (`internal/collector/`)

实现 Prometheus Collector 接口，生成监控指标。

#### 指标生成流程

```
1. 读取基线清单 (expectedGPUs)
2. 扫描当前 PCI 设备 (pciDevices)
3. 对比每个预期 GPU:
   a. gpu_expected = 1 (恒定)
   b. 检查是否在 pciDevices 中
      - present ? gpu_present=1 : gpu_present=0
   c. 检查 revision
      - rev=="a1" ? gpu_rev_ok=1 : gpu_rev_ok=0
   d. 综合判断
      - present && rev=="a1" ? gpu_ok=1 : gpu_ok=0
4. 输出所有指标
```

#### 指标定义

| 指标名 | 类型 | 说明 |
|--------|------|------|
| gpu_expected | gauge | 基线清单中的预期 GPU（恒为 1） |
| gpu_present | gauge | GPU 是否在 lspci 中 (1=是, 0=否) |
| gpu_rev_ok | gauge | GPU revision 是否正确 (1=a1, 0=其他) |
| gpu_ok | gauge | GPU 综合健康状态 (1=健康, 0=异常) |

#### 标签

所有指标都包含以下标签：
- `index`: GPU 索引
- `uuid`: GPU UUID
- `pci_bus_id`: PCI Bus ID
- `model`: GPU 型号

### 4. Server Module (`internal/server/`)

HTTP 服务器，提供 Prometheus 抓取端点。

#### 端点

- `GET /metrics`: Prometheus 指标（text/plain）
- `GET /health`: 健康检查（返回 "OK"）
- `GET /`: 欢迎页面（HTML）

### 5. Main Program (`cmd/exporter/main.go`)

程序入口，负责：
1. 解析命令行参数
2. 初始化日志
3. 检查/生成基线清单
4. 注册 Prometheus Collector
5. 启动 HTTP 服务器

## 数据流

### 启动流程

```
1. 解析命令行参数
2. 配置日志
3. 初始化 Storage
4. 检查清单文件
   ├─ 存在 → 加载
   └─ 不存在 → nvidia-smi 扫描 → 保存
5. 创建 GPUCollector
6. 注册到 Prometheus Registry
7. 启动 HTTP Server
```

### Metrics 抓取流程

```
1. Prometheus 发起 GET /metrics
2. HTTP Server 调用 GPUCollector.Collect()
3. GPUCollector 执行 lspci 扫描
4. 对比基线清单，生成指标
5. 返回 Prometheus 格式的 metrics
```

## 关键设计决策

### 1. 为什么首次用 nvidia-smi，后续用 lspci？

- **nvidia-smi**: 提供完整的 GPU 信息（UUID、型号等），但在 GPU 掉卡时会失败或不显示
- **lspci**: 直接扫描 PCI 总线，可以检测到 GPU 是否物理存在，不依赖驱动状态

### 2. 为什么检查 revision？

- NVIDIA GPU 的 `rev a1` 是正常工作状态的标识
- 如果 revision 不是 `a1`，可能表示 GPU 处于异常状态（即使物理存在）

### 3. 为什么提供多个指标？

- `gpu_expected`: 提供静态清单，便于查看应该有多少 GPU
- `gpu_present`: 专门检测物理掉卡
- `gpu_rev_ok`: 专门检测 revision 异常
- `gpu_ok`: 提供一个综合判断，方便告警

### 4. 为什么不使用 DCGM 或 nvidia_gpu_exporter？

- **专注性**: 仅关注掉卡检测，不需要性能指标
- **可靠性**: 不依赖 NVIDIA 驱动的复杂接口
- **轻量级**: 单一二进制，无额外依赖

## 性能考虑

### 资源消耗

- **内存**: < 50MB
- **CPU**: < 0.1% (idle), < 2% (scraping)
- **磁盘**: 清单文件 < 10KB

### 执行时间

- `nvidia-smi` 扫描: 200-500ms (仅首次)
- `lspci` 扫描: 50-100ms (每次抓取)
- Metrics 生成: < 10ms

### 可扩展性

- 单节点支持监控数百张 GPU
- 使用 DaemonSet 可扩展到数千节点

## 容错与可靠性

### 错误处理

1. **nvidia-smi 失败**: 启动失败，打印错误（因为无法建立基线）
2. **lspci 失败**: 将所有 GPU 标记为异常，并记录错误日志
3. **清单文件损坏**: 启动失败，提示重新生成

### 日志级别

- **ERROR**: 系统命令失败、文件操作失败
- **WARN**: GPU 掉卡、revision 异常
- **INFO**: 启动信息、扫描结果、配置信息
- **DEBUG**: 每个 PCI 设备的详细信息

## 安全考虑

### 权限要求

- 需要 root 权限（或 sudo）来执行 `nvidia-smi` 和 `lspci`
- 在 Kubernetes 中需要 `privileged: true` 访问 PCI 设备

### 攻击面

- 仅监听本地端口（可配置）
- 无认证（通常由 Prometheus 网络隔离保护）
- 不执行用户输入的命令
- 只读操作（除了写清单文件）

## 未来扩展

### 可能的增强

1. **多种 GPU 支持**: AMD、Intel GPU
2. **自动恢复**: 检测到掉卡后尝试重置
3. **历史追踪**: 记录掉卡历史和恢复时间
4. **通知集成**: 直接发送告警到 Slack、钉钉等
5. **Web UI**: 提供可视化界面
6. **配置文件**: 支持 YAML 配置文件而不仅是命令行参数

## 相关项目

- [NVIDIA DCGM](https://github.com/NVIDIA/dcgm-exporter): NVIDIA 官方监控工具
- [nvidia_gpu_prometheus_exporter](https://github.com/mindprince/nvidia_gpu_prometheus_exporter): 基于 nvidia-smi 的通用 GPU exporter

