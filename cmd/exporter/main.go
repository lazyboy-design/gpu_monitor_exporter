package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/huangfuzepeng/gpu_monitor_exporter/internal/collector"
	"github.com/huangfuzepeng/gpu_monitor_exporter/internal/gpu"
	"github.com/huangfuzepeng/gpu_monitor_exporter/internal/server"
	"github.com/huangfuzepeng/gpu_monitor_exporter/internal/storage"
	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
)

var (
	// 构建时注入
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	// 命令行参数
	var (
		listenAddr      = flag.String("listen-address", "0.0.0.0:9108", "监听地址和端口")
		inventoryFile   = flag.String("inventory-file", "/etc/gpu-monitor-exporter/expected.json", "GPU 基线清单文件路径")
		forceRebaseline = flag.Bool("force-rebaseline", false, "强制重新生成基线清单（覆盖现有文件）")
		logLevel        = flag.String("log-level", "info", "日志级别 (debug, info, warn, error)")
		showVersion     = flag.Bool("version", false, "显示版本信息")
	)
	flag.Parse()

	// 显示版本
	if *showVersion {
		fmt.Printf("GPU Monitor Exporter\n")
		fmt.Printf("Version: %s\n", Version)
		fmt.Printf("BuildTime: %s\n", BuildTime)
		os.Exit(0)
	}

	// 配置日志
	level, err := log.ParseLevel(*logLevel)
	if err != nil {
		log.Fatalf("无效的日志级别: %s", *logLevel)
	}
	log.SetLevel(level)
	log.SetFormatter(&log.TextFormatter{
		FullTimestamp: true,
	})

	log.Infof("GPU Monitor Exporter 启动中 (version=%s, build=%s)", Version, BuildTime)

	// 初始化存储
	store := storage.NewStore(*inventoryFile)

	var expectedGPUs []gpu.ExpectedGPU

	// 检查清单文件是否存在
	if store.Exists() && !*forceRebaseline {
		log.Infof("检测到现有清单文件: %s", *inventoryFile)
		expectedGPUs, err = store.Load()
		if err != nil {
			log.Fatalf("加载清单文件失败: %v", err)
		}
	} else {
		// 执行基线扫描
		if *forceRebaseline {
			log.Infof("强制重新生成基线清单")
		} else {
			log.Infof("清单文件不存在，执行基线扫描")
		}

		expectedGPUs, err = gpu.ScanGPUsWithNvidiaSMI()
		if err != nil {
			log.Fatalf("nvidia-smi 基线扫描失败: %v", err)
		}

		if len(expectedGPUs) == 0 {
			log.Fatalf("未检测到任何 GPU，无法生成基线清单")
		}

		// 保存清单
		if err := store.Save(expectedGPUs); err != nil {
			log.Fatalf("保存清单文件失败: %v", err)
		}
	}

	log.Infof("基线清单包含 %d 张 GPU", len(expectedGPUs))
	for _, g := range expectedGPUs {
		log.Infof("  - GPU %s: %s (PCI: %s, UUID: %s)", g.Index, g.Model, g.PCIBusID, g.UUID)
	}

	// 创建 Prometheus 注册表和收集器
	registry := prometheus.NewRegistry()
	gpuCollector := collector.NewGPUCollector(expectedGPUs)
	registry.MustRegister(gpuCollector)

	// 启动 HTTP 服务器
	srv := server.NewServer(*listenAddr, registry)
	if err := srv.Start(); err != nil {
		log.Fatalf("服务器错误: %v", err)
	}
}
