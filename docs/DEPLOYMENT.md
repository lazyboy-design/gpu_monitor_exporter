# 部署指南

本文档详细介绍在不同环境下部署 GPU Monitor Exporter 的方法。

## 目录

- [Systemd 部署](#systemd-部署)
- [Kubernetes 部署](#kubernetes-部署)
- [Docker 部署](#docker-部署)
- [手动部署](#手动部署)

## Systemd 部署

适用于物理服务器或虚拟机环境。

### 自动安装

使用提供的安装脚本：

```bash
cd deploy/systemd
sudo ./install.sh
```

脚本会自动执行以下操作：
1. 编译二进制文件
2. 安装到 `/usr/local/bin/`
3. 创建配置目录 `/etc/gpu-monitor-exporter/`
4. 安装 systemd 服务
5. 生成基线清单

### 手动安装

如果需要手动控制安装过程：

```bash
# 1. 编译
make build

# 2. 安装二进制文件
sudo install -m 755 gpu-monitor-exporter /usr/local/bin/

# 3. 创建配置目录
sudo mkdir -p /etc/gpu-monitor-exporter

# 4. 生成基线清单
sudo /usr/local/bin/gpu-monitor-exporter --force-rebaseline &
sleep 3
sudo pkill gpu-monitor-exporter

# 5. 安装 systemd 服务
sudo cp deploy/systemd/gpu-monitor-exporter.service /etc/systemd/system/
sudo systemctl daemon-reload

# 6. 启动服务
sudo systemctl start gpu-monitor-exporter
sudo systemctl enable gpu-monitor-exporter
```

### 服务管理

```bash
# 启动服务
sudo systemctl start gpu-monitor-exporter

# 停止服务
sudo systemctl stop gpu-monitor-exporter

# 重启服务
sudo systemctl restart gpu-monitor-exporter

# 查看状态
sudo systemctl status gpu-monitor-exporter

# 查看日志
sudo journalctl -u gpu-monitor-exporter -f

# 开机自启
sudo systemctl enable gpu-monitor-exporter

# 取消自启
sudo systemctl disable gpu-monitor-exporter
```

### 自定义配置

编辑 `/etc/systemd/system/gpu-monitor-exporter.service`：

```ini
[Service]
ExecStart=/usr/local/bin/gpu-monitor-exporter \
    --listen-address=0.0.0.0:9108 \
    --inventory-file=/etc/gpu-monitor-exporter/expected.json \
    --log-level=info
```

修改后重新加载：

```bash
sudo systemctl daemon-reload
sudo systemctl restart gpu-monitor-exporter
```

## Kubernetes 部署

适用于容器化环境，使用 DaemonSet 在每个 GPU 节点上运行。

### 前置要求

- Kubernetes 集群
- 节点上已安装 NVIDIA 驱动
- 节点已打标签 `nvidia.com/gpu=true`

### 快速部署

```bash
# 应用 DaemonSet
kubectl apply -f deploy/kubernetes/daemonset.yaml

# 查看 Pod 状态
kubectl get pods -n gpu-monitoring -o wide

# 查看日志
kubectl logs -n gpu-monitoring -l app=gpu-monitor-exporter -f
```

### 构建 Docker 镜像

```bash
# 构建镜像
make docker-build

# 或手动构建
docker build -t gpu-monitor-exporter:v1.0.0 .

# 推送到私有仓库
docker tag gpu-monitor-exporter:v1.0.0 your-registry/gpu-monitor-exporter:v1.0.0
docker push your-registry/gpu-monitor-exporter:v1.0.0
```

更新 `deploy/kubernetes/daemonset.yaml` 中的镜像地址：

```yaml
containers:
- name: exporter
  image: your-registry/gpu-monitor-exporter:v1.0.0
```

### 验证部署

```bash
# 检查 Pod 是否运行
kubectl get pods -n gpu-monitoring

# 检查 Service
kubectl get svc -n gpu-monitoring

# 端口转发测试
kubectl port-forward -n gpu-monitoring <pod-name> 9108:9108

# 在另一个终端测试
curl http://localhost:9108/metrics
```

### 节点选择器

默认配置使用节点选择器，只在有 GPU 的节点运行：

```yaml
nodeSelector:
  nvidia.com/gpu: "true"
```

如需在所有节点运行，删除此配置。

### 资源限制

根据实际情况调整资源限制：

```yaml
resources:
  requests:
    memory: "64Mi"
    cpu: "100m"
  limits:
    memory: "128Mi"
    cpu: "200m"
```

### Prometheus 自动发现

DaemonSet 包含 Prometheus annotations：

```yaml
annotations:
  prometheus.io/scrape: "true"
  prometheus.io/port: "9108"
  prometheus.io/path: "/metrics"
```

Prometheus 会自动发现并抓取指标。

## Docker 部署

适用于单机 Docker 环境。

### 构建镜像

```bash
docker build -t gpu-monitor-exporter:v1.0.0 .
```

### 运行容器

```bash
docker run -d \
  --name gpu-monitor-exporter \
  --privileged \
  --net=host \
  -v /var/lib/gpu-monitor-exporter:/data \
  gpu-monitor-exporter:v1.0.0 \
  --listen-address=0.0.0.0:9108 \
  --inventory-file=/data/expected.json \
  --log-level=info
```

参数说明：
- `--privileged`: 需要访问 PCI 设备
- `--net=host`: 使用主机网络（或使用 `-p 9108:9108`）
- `-v`: 持久化清单文件

### 验证运行

```bash
# 查看容器状态
docker ps | grep gpu-monitor-exporter

# 查看日志
docker logs -f gpu-monitor-exporter

# 测试 metrics
curl http://localhost:9108/metrics
```

### 停止和删除

```bash
# 停止
docker stop gpu-monitor-exporter

# 删除
docker rm gpu-monitor-exporter

# 删除镜像
docker rmi gpu-monitor-exporter:v1.0.0
```

## 手动部署

适用于开发或测试环境。

### 编译

```bash
# 克隆仓库
git clone https://github.com/huangfuzepeng/gpu_monitor_exporter.git
cd gpu_monitor_exporter

# 下载依赖
go mod download

# 编译
make build
```

### 运行

```bash
# 使用默认配置
./gpu-monitor-exporter

# 自定义配置
./gpu-monitor-exporter \
  --listen-address=0.0.0.0:9108 \
  --inventory-file=./expected.json \
  --log-level=debug

# 后台运行
nohup ./gpu-monitor-exporter > exporter.log 2>&1 &

# 查看进程
ps aux | grep gpu-monitor-exporter

# 停止
pkill gpu-monitor-exporter
```

## Prometheus 集成

### 静态配置

在 `prometheus.yml` 中添加：

```yaml
scrape_configs:
  - job_name: 'gpu-monitor-exporter'
    scrape_interval: 30s
    static_configs:
      - targets:
        - 'gpu-node-1:9108'
        - 'gpu-node-2:9108'
        - 'gpu-node-3:9108'
        labels:
          cluster: 'production'
```

### Kubernetes 服务发现

```yaml
scrape_configs:
  - job_name: 'gpu-monitor-exporter-k8s'
    scrape_interval: 30s
    kubernetes_sd_configs:
    - role: pod
      namespaces:
        names:
        - gpu-monitoring
    relabel_configs:
    - source_labels: [__meta_kubernetes_pod_label_app]
      action: keep
      regex: gpu-monitor-exporter
    - source_labels: [__meta_kubernetes_pod_ip]
      action: replace
      target_label: __address__
      replacement: $1:9108
    - source_labels: [__meta_kubernetes_pod_node_name]
      action: replace
      target_label: node
```

### 告警规则

将 `deploy/prometheus/alert-rules.yaml` 添加到 Prometheus：

```bash
# 复制文件
sudo cp deploy/prometheus/alert-rules.yaml /etc/prometheus/rules/

# 在 prometheus.yml 中引用
rule_files:
  - "/etc/prometheus/rules/alert-rules.yaml"

# 重启 Prometheus
sudo systemctl restart prometheus
```

## 高可用部署

### 多实例部署

在每个 GPU 节点上运行独立实例：

```bash
# 节点 1
./gpu-monitor-exporter --listen-address=node1:9108

# 节点 2
./gpu-monitor-exporter --listen-address=node2:9108

# 节点 3
./gpu-monitor-exporter --listen-address=node3:9108
```

Prometheus 配置多个 target：

```yaml
static_configs:
  - targets:
    - 'node1:9108'
    - 'node2:9108'
    - 'node3:9108'
```

### 监控 Exporter 自身

在 Prometheus 告警规则中添加：

```yaml
- alert: GPUMonitorExporterDown
  expr: up{job="gpu-monitor-exporter"} == 0
  for: 5m
  labels:
    severity: warning
  annotations:
    summary: "GPU Monitor Exporter 不可用"
```

## 故障排查

### 问题 1: 权限不足

**症状**：`nvidia-smi: command not found` 或 `permission denied`

**解决**：
```bash
# 使用 root 权限
sudo ./gpu-monitor-exporter

# 或在 systemd 中配置
User=root
```

### 问题 2: 端口被占用

**症状**：`bind: address already in use`

**解决**：
```bash
# 查看占用端口的进程
sudo lsof -i :9108

# 更换端口
./gpu-monitor-exporter --listen-address=0.0.0.0:19108
```

### 问题 3: Kubernetes Pod 无法启动

**症状**：Pod 一直 CrashLoopBackOff

**解决**：
```bash
# 查看日志
kubectl logs -n gpu-monitoring <pod-name>

# 检查节点是否有 GPU
kubectl get nodes --show-labels | grep nvidia

# 检查 privileged 权限
kubectl describe pod -n gpu-monitoring <pod-name>
```

### 问题 4: 清单文件损坏

**症状**：`解析清单文件失败`

**解决**：
```bash
# 删除旧清单
sudo rm /etc/gpu-monitor-exporter/expected.json

# 重新生成
sudo ./gpu-monitor-exporter --force-rebaseline
```

## 安全加固

### 限制监听地址

仅监听 localhost：

```bash
./gpu-monitor-exporter --listen-address=127.0.0.1:9108
```

### 使用防火墙

```bash
# 仅允许 Prometheus 服务器访问
sudo ufw allow from <prometheus-ip> to any port 9108
```

### TLS 加密（未来支持）

当前版本不支持 TLS，建议使用反向代理：

```nginx
server {
    listen 9108 ssl;
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location / {
        proxy_pass http://localhost:19108;
    }
}
```

## 性能优化

### 调整抓取间隔

根据实际需求调整 Prometheus 抓取间隔：

```yaml
scrape_configs:
  - job_name: 'gpu-monitor-exporter'
    scrape_interval: 60s  # 降低频率
```

### 日志级别

生产环境建议使用 `info` 或 `warn`：

```bash
./gpu-monitor-exporter --log-level=warn
```

## 监控和告警

### Grafana 面板

导入预定义的 Grafana Dashboard（如有）或自定义面板：

```promql
# GPU 健康状态面板
gpu_ok

# 掉卡告警面板
gpu_present == 0
```

### 告警渠道

配置 Alertmanager 发送告警到：
- 邮件
- Slack
- 钉钉
- 企业微信
- PagerDuty

## 更新和升级

### 更新 Exporter

```bash
# 1. 下载新版本
git pull

# 2. 重新编译
make build

# 3. 停止服务
sudo systemctl stop gpu-monitor-exporter

# 4. 替换二进制
sudo install -m 755 gpu-monitor-exporter /usr/local/bin/

# 5. 启动服务
sudo systemctl start gpu-monitor-exporter
```

### 重新生成基线

硬件变更后需要重新生成：

```bash
sudo systemctl stop gpu-monitor-exporter
sudo rm /etc/gpu-monitor-exporter/expected.json
sudo systemctl start gpu-monitor-exporter
```

或使用参数：

```bash
sudo /usr/local/bin/gpu-monitor-exporter --force-rebaseline
```

## 卸载

### Systemd 卸载

```bash
# 停止并禁用服务
sudo systemctl stop gpu-monitor-exporter
sudo systemctl disable gpu-monitor-exporter

# 删除服务文件
sudo rm /etc/systemd/system/gpu-monitor-exporter.service
sudo systemctl daemon-reload

# 删除二进制文件
sudo rm /usr/local/bin/gpu-monitor-exporter

# 删除数据（可选）
sudo rm -rf /etc/gpu-monitor-exporter
```

### Kubernetes 卸载

```bash
kubectl delete -f deploy/kubernetes/daemonset.yaml
```

### Docker 卸载

```bash
docker stop gpu-monitor-exporter
docker rm gpu-monitor-exporter
docker rmi gpu-monitor-exporter:v1.0.0
```

