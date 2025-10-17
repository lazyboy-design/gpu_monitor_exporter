FROM golang:1.21-alpine AS builder

WORKDIR /build

# 安装构建依赖
RUN apk add --no-cache git make

# 复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建
RUN make build

# 运行时镜像
FROM alpine:latest

# 安装运行时依赖
RUN apk add --no-cache pciutils

WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /build/gpu-monitor-exporter /usr/local/bin/gpu-monitor-exporter

# 创建数据目录
RUN mkdir -p /data

# 暴露端口
EXPOSE 9108

# 健康检查
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --quiet --tries=1 --spider http://localhost:9108/health || exit 1

# 默认命令
ENTRYPOINT ["/usr/local/bin/gpu-monitor-exporter"]
CMD ["--listen-address=0.0.0.0:9108", "--inventory-file=/data/expected.json", "--log-level=info"]

