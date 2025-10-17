# 编译说明

## 快速编译

### 当前平台编译

```bash
make build
```

生成文件：`gpu-monitor-exporter`

### Linux 平台编译

```bash
make build-linux
```

生成文件：`gpu-monitor-exporter-linux-amd64`

特性：
- 静态链接（statically linked）
- 无 CGO 依赖
- 可在任何 Linux amd64 系统上运行

### 编译所有平台

```bash
make build-all
```

生成文件：
- `gpu-monitor-exporter` - 当前平台版本
- `gpu-monitor-exporter-linux-amd64` - Linux 版本

## 编译选项说明

### 基础编译
```bash
# 当前平台
make build

# Linux amd64（从 macOS/Windows 交叉编译）
make build-linux
```

### 自定义版本号
```bash
make build VERSION=v1.2.0
make build-linux VERSION=v1.2.0
```

### 清理编译产物
```bash
make clean
```

## 编译环境要求

- Go 1.21 或更高版本
- make 工具

## 验证编译结果

### 查看版本信息

```bash
# 当前平台
./gpu-monitor-exporter --version

# Linux 版本（需要在 Linux 系统上运行）
./gpu-monitor-exporter-linux-amd64 --version
```

### 查看文件信息

```bash
# 查看文件大小
ls -lh gpu-monitor-exporter*

# 查看文件类型（Linux）
file gpu-monitor-exporter-linux-amd64
```

输出示例：
```
gpu-monitor-exporter-linux-amd64: ELF 64-bit LSB executable, x86-64, version 1 (SYSV), statically linked, Go BuildID=...
```

## 交叉编译说明

### 从 macOS 编译 Linux 版本

```bash
make build-linux
```

Go 会自动进行交叉编译，无需额外工具。

### 从 Windows 编译 Linux 版本

在 PowerShell 或 CMD 中：

```powershell
# PowerShell
$env:CGO_ENABLED=0
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -ldflags "-X main.Version=v1.0.0 -X main.BuildTime=$(Get-Date -Format 'yyyy-MM-dd_HH:mm:ss')" -o gpu-monitor-exporter-linux-amd64 cmd/exporter/main.go
```

或使用 make（需要安装 make for Windows）：

```bash
make build-linux
```

## 编译优化

### 减小二进制文件大小

```bash
# 使用 -s -w 去除调试信息
go build -ldflags "-s -w -X main.Version=v1.0.0" -o gpu-monitor-exporter cmd/exporter/main.go
```

文件大小对比：
- 完整版本（带调试信息）: ~12MB
- 精简版本（无调试信息）: ~8MB

### 启用编译缓存

```bash
# 查看编译缓存
go env GOCACHE

# 清理缓存
go clean -cache
```

## 依赖管理

### 下载依赖

```bash
go mod download
```

### 更新依赖

```bash
go get -u ./...
go mod tidy
```

### 查看依赖

```bash
go list -m all
```

## 常见问题

### 问题 1: go: command not found

**解决**：安装 Go

```bash
# macOS
brew install go

# Linux
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### 问题 2: make: command not found

**解决**：安装 make

```bash
# macOS
xcode-select --install

# Ubuntu/Debian
sudo apt-get install build-essential

# CentOS/RHEL
sudo yum install make
```

### 问题 3: 编译失败 - 依赖下载问题

**解决**：设置 Go 代理

```bash
# 使用国内镜像（中国大陆）
export GOPROXY=https://goproxy.cn,direct

# 或使用官方代理
export GOPROXY=https://proxy.golang.org,direct
```

### 问题 4: 交叉编译失败

**解决**：确保设置正确的环境变量

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ...
```

## 高级编译

### 编译时注入 Git 信息

修改 Makefile 添加 Git commit：

```makefile
GIT_COMMIT=$(shell git rev-parse --short HEAD)
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"
```

### 多平台编译脚本

创建 `build-all-platforms.sh`：

```bash
#!/bin/bash
VERSION=${1:-v1.0.0}

# Linux amd64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-X main.Version=$VERSION" -o gpu-monitor-exporter-linux-amd64 cmd/exporter/main.go

# Linux arm64
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags "-X main.Version=$VERSION" -o gpu-monitor-exporter-linux-arm64 cmd/exporter/main.go

# macOS amd64
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags "-X main.Version=$VERSION" -o gpu-monitor-exporter-darwin-amd64 cmd/exporter/main.go

# macOS arm64
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags "-X main.Version=$VERSION" -o gpu-monitor-exporter-darwin-arm64 cmd/exporter/main.go

echo "All platforms built successfully"
```

## 测试编译结果

```bash
# 编译
make build-all

# 运行测试
make test

# 本地测试
./examples/test-locally.sh
```

## 生产环境编译建议

1. **使用版本号标记**
   ```bash
   make build-linux VERSION=v1.0.0
   ```

2. **验证编译结果**
   ```bash
   ./gpu-monitor-exporter-linux-amd64 --version
   ```

3. **检查二进制文件**
   ```bash
   file gpu-monitor-exporter-linux-amd64
   ls -lh gpu-monitor-exporter-linux-amd64
   ```

4. **运行测试**
   ```bash
   make test
   ```

## 部署编译产物

### 复制到目标服务器

```bash
# 使用 scp
scp gpu-monitor-exporter-linux-amd64 user@gpu-server:/tmp/

# 在目标服务器上
sudo mv /tmp/gpu-monitor-exporter-linux-amd64 /usr/local/bin/gpu-monitor-exporter
sudo chmod +x /usr/local/bin/gpu-monitor-exporter
```

### 使用 rsync

```bash
rsync -avz gpu-monitor-exporter-linux-amd64 user@gpu-server:/usr/local/bin/gpu-monitor-exporter
```

## 更多信息

- 主文档: `README.md`
- 快速开始: `QUICKSTART.md`
- 使用说明: `USAGE.md`

