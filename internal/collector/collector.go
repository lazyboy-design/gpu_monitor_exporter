package collector

import (
	"os"
	"strconv"
	"strings"

	"github.com/huangfuzepeng/gpu_monitor_exporter/internal/gpu"
	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
)

// GPUCollector 实现 Prometheus Collector 接口
type GPUCollector struct {
	expectedGPUs []gpu.ExpectedGPU

	// 指标描述
	gpuExpectedDesc         *prometheus.Desc
	gpuPresentDesc          *prometheus.Desc
	gpuRevOkDesc            *prometheus.Desc
	gpuOkDesc               *prometheus.Desc
	nvidiaSmiErrorDesc      *prometheus.Desc
	nvidiaSmiErrorCount     *prometheus.CounterVec
	gpuLinkWidthMaxDesc     *prometheus.Desc
	gpuLinkWidthCurrentDesc *prometheus.Desc
	gpuLinkWidthOkDesc      *prometheus.Desc
}

// NewGPUCollector 创建一个新的 GPU 收集器
func NewGPUCollector(expectedGPUs []gpu.ExpectedGPU) *GPUCollector {
	return &GPUCollector{
		expectedGPUs: expectedGPUs,
		gpuExpectedDesc: prometheus.NewDesc(
			"gpu_expected",
			"Expected GPUs on this host (constant 1 per expected GPU)",
			[]string{"index", "uuid", "pci_bus_id", "model"},
			nil,
		),
		gpuPresentDesc: prometheus.NewDesc(
			"gpu_present",
			"GPU is present in lspci output (1=present, 0=missing)",
			[]string{"index", "uuid", "pci_bus_id", "model"},
			nil,
		),
		gpuRevOkDesc: prometheus.NewDesc(
			"gpu_rev_ok",
			"GPU revision is correct (1=rev a1, 0=other or missing)",
			[]string{"index", "uuid", "pci_bus_id", "model"},
			nil,
		),
		gpuOkDesc: prometheus.NewDesc(
			"gpu_ok",
			"GPU is healthy (1=present and rev a1, 0=unhealthy)",
			[]string{"index", "uuid", "pci_bus_id", "model"},
			nil,
		),
		nvidiaSmiErrorDesc: prometheus.NewDesc(
			"gpu_nvidia_smi_error",
			"nvidia-smi command output contains ERR (1=error detected, 0=normal)",
			[]string{"hostname"},
			nil,
		),
		nvidiaSmiErrorCount: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "gpu_nvidia_smi_error_count_total",
				Help: "Total count of nvidia-smi errors detected",
			},
			[]string{"hostname"},
		),
		gpuLinkWidthMaxDesc: prometheus.NewDesc(
			"gpu_pcie_link_width_max",
			"Maximum PCIe link width for GPU (numeric value, e.g., 16 for 16x)",
			[]string{"index", "uuid", "pci_bus_id", "model"},
			nil,
		),
		gpuLinkWidthCurrentDesc: prometheus.NewDesc(
			"gpu_pcie_link_width_current",
			"Current PCIe link width for GPU (numeric value, e.g., 16 for 16x)",
			[]string{"index", "uuid", "pci_bus_id", "model"},
			nil,
		),
		gpuLinkWidthOkDesc: prometheus.NewDesc(
			"gpu_pcie_link_width_ok",
			"PCIe link width is correct (1=max equals current, 0=mismatch)",
			[]string{"index", "uuid", "pci_bus_id", "model"},
			nil,
		),
	}
}

// Describe 实现 prometheus.Collector 接口
func (c *GPUCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.gpuExpectedDesc
	ch <- c.gpuPresentDesc
	ch <- c.gpuRevOkDesc
	ch <- c.gpuOkDesc
	ch <- c.nvidiaSmiErrorDesc
	c.nvidiaSmiErrorCount.Describe(ch)
	ch <- c.gpuLinkWidthMaxDesc
	ch <- c.gpuLinkWidthCurrentDesc
	ch <- c.gpuLinkWidthOkDesc
}

// Collect 实现 prometheus.Collector 接口
func (c *GPUCollector) Collect(ch chan<- prometheus.Metric) {
	// 获取主机名用于标签
	hostname, err := getHostname()
	if err != nil {
		log.Warnf("获取主机名失败: %v，使用默认值", err)
		hostname = "unknown"
	}

	// 检查 nvidia-smi 错误状态
	nvidiaSmiStatus, err := gpu.CheckNvidiaSMIErrors()
	if err != nil {
		log.Errorf("检查 nvidia-smi 错误失败: %v", err)
		// 如果检查失败，报告为有错误
		ch <- prometheus.MustNewConstMetric(
			c.nvidiaSmiErrorDesc,
			prometheus.GaugeValue,
			1,
			hostname,
		)
	} else {
		errorValue := 0.0
		if nvidiaSmiStatus.HasError {
			errorValue = 1.0
			// 记录错误行信息
			for _, errLine := range nvidiaSmiStatus.ErrorLines {
				log.Warnf("nvidia-smi 错误: %s", errLine)
			}
			// 增加错误计数
			c.nvidiaSmiErrorCount.WithLabelValues(hostname).Inc()
		}
		ch <- prometheus.MustNewConstMetric(
			c.nvidiaSmiErrorDesc,
			prometheus.GaugeValue,
			errorValue,
			hostname,
		)
	}

	// 收集 CounterVec 指标
	c.nvidiaSmiErrorCount.Collect(ch)

	// 获取 GPU Link Width 信息
	gpuLinkWidthMap := make(map[string]gpu.GPUInfo)
	gpuInfos, err := gpu.GetGPULinkWidth()
	if err != nil {
		log.Errorf("获取 GPU Link Width 信息失败: %v", err)
	} else {
		// 建立 PCI Bus ID 到 GPU Info 的映射
		log.Debugf("开始构建 GPU Link Width 映射，共 %d 张 GPU", len(gpuInfos))
		for _, gpuInfo := range gpuInfos {
			normalizedBusID := gpu.NormalizePCIBusID(gpuInfo.PCIBusID)
			gpuLinkWidthMap[normalizedBusID] = gpuInfo
			log.Debugf("Link Width 映射: 原始=%q, 归一化=%q, Max=%q, Current=%q",
				gpuInfo.PCIBusID, normalizedBusID, gpuInfo.LinkWidth.Max, gpuInfo.LinkWidth.Current)
		}
		log.Debugf("GPU Link Width 映射完成，映射表大小: %d", len(gpuLinkWidthMap))
	}

	// 扫描当前 PCI 设备
	pciDevices, err := gpu.ScanPCIDevices()
	if err != nil {
		log.Errorf("扫描 PCI 设备失败: %v", err)
		// 即使失败也要报告预期的 GPU（全部标记为异常）
		pciDevices = make(map[string]gpu.PCIDevice)
	}

	// 遍历所有预期的 GPU
	for _, expectedGPU := range c.expectedGPUs {
		labels := []string{
			expectedGPU.Index,
			expectedGPU.UUID,
			expectedGPU.PCIBusID,
			expectedGPU.Model,
		}

		// 1. gpu_expected 恒为 1（静态清单）
		ch <- prometheus.MustNewConstMetric(
			c.gpuExpectedDesc,
			prometheus.GaugeValue,
			1,
			labels...,
		)

		// 归一化 PCI Bus ID 进行匹配
		normalizedBusID := gpu.NormalizePCIBusID(expectedGPU.PCIBusID)
		device, present := pciDevices[normalizedBusID]

		// 2. gpu_present: 是否在 lspci 中出现
		gpuPresent := 0.0
		if present {
			gpuPresent = 1.0
		}
		ch <- prometheus.MustNewConstMetric(
			c.gpuPresentDesc,
			prometheus.GaugeValue,
			gpuPresent,
			labels...,
		)

		// 3. gpu_rev_ok: revision 是否为 a1
		gpuRevOk := 0.0
		if present && device.Revision == "a1" {
			gpuRevOk = 1.0
		}
		ch <- prometheus.MustNewConstMetric(
			c.gpuRevOkDesc,
			prometheus.GaugeValue,
			gpuRevOk,
			labels...,
		)

		// 4. gpu_ok: 综合健康状态（present 且 rev a1）
		gpuOk := 0.0
		if present && device.Revision == "a1" {
			gpuOk = 1.0
		}
		ch <- prometheus.MustNewConstMetric(
			c.gpuOkDesc,
			prometheus.GaugeValue,
			gpuOk,
			labels...,
		)

		// 5. gpu_pcie_link_width_max, gpu_pcie_link_width_current 和 gpu_pcie_link_width_ok
		log.Debugf("尝试匹配 GPU Link Width: expectedGPU.PCIBusID=%q, normalizedBusID=%q",
			expectedGPU.PCIBusID, normalizedBusID)

		if gpuInfo, hasLinkWidth := gpuLinkWidthMap[normalizedBusID]; hasLinkWidth {
			log.Debugf("找到 Link Width 数据: GPU index=%s, Max=%q, Current=%q",
				expectedGPU.Index, gpuInfo.LinkWidth.Max, gpuInfo.LinkWidth.Current)

			// 只有在链路宽度数据有效时才输出指标和检查异常
			if gpuInfo.LinkWidth.Max != "" && gpuInfo.LinkWidth.Current != "" {
				maxWidth := parseLinkWidth(gpuInfo.LinkWidth.Max)
				currentWidth := parseLinkWidth(gpuInfo.LinkWidth.Current)

				log.Debugf("输出 Link Width 指标: GPU index=%s, MaxWidth=%.0f, CurrentWidth=%.0f",
					expectedGPU.Index, maxWidth, currentWidth)

				// 输出数值型指标
				ch <- prometheus.MustNewConstMetric(
					c.gpuLinkWidthMaxDesc,
					prometheus.GaugeValue,
					maxWidth,
					labels...,
				)

				ch <- prometheus.MustNewConstMetric(
					c.gpuLinkWidthCurrentDesc,
					prometheus.GaugeValue,
					currentWidth,
					labels...,
				)

				// 输出布尔型指标：Max == Current 时为 1，否则为 0
				linkWidthOk := 0.0
				if gpuInfo.LinkWidth.Max == gpuInfo.LinkWidth.Current {
					linkWidthOk = 1.0
				}

				ch <- prometheus.MustNewConstMetric(
					c.gpuLinkWidthOkDesc,
					prometheus.GaugeValue,
					linkWidthOk,
					labels...,
				)

				// 检测链路宽度不一致
				if gpuInfo.LinkWidth.Max != gpuInfo.LinkWidth.Current {
					log.Warnf("GPU %s (index=%s, pci=%s) PCIe 链路宽度异常: Max=%s, Current=%s",
						expectedGPU.UUID, expectedGPU.Index, expectedGPU.PCIBusID,
						gpuInfo.LinkWidth.Max, gpuInfo.LinkWidth.Current)
				}
			} else {
				log.Debugf("GPU index=%s Link Width 数据不完整，跳过输出指标", expectedGPU.Index)
			}
		} else {
			log.Debugf("未找到 GPU index=%s 的 Link Width 数据，normalizedBusID=%q 不在映射表中",
				expectedGPU.Index, normalizedBusID)
		}

		// 日志记录异常
		if !present {
			log.Warnf("GPU %s (index=%s, pci=%s) 掉卡: lspci 中未检测到",
				expectedGPU.UUID, expectedGPU.Index, expectedGPU.PCIBusID)
		} else if device.Revision != "a1" {
			log.Warnf("GPU %s (index=%s, pci=%s) 异常: revision=%s (期望 a1)",
				expectedGPU.UUID, expectedGPU.Index, expectedGPU.PCIBusID, device.Revision)
		}
	}
}

// getHostname 获取主机名
func getHostname() (string, error) {
	return os.Hostname()
}

// parseLinkWidth 解析链路宽度字符串，返回数值（如 "16x" -> 16）
func parseLinkWidth(width string) float64 {
	// 移除 "x" 后缀并转换为数字
	width = strings.TrimSpace(width)

	// 处理空字符串或 N/A
	if width == "" || width == "N/A" {
		return 0
	}

	width = strings.TrimSuffix(width, "x")

	value, err := strconv.ParseFloat(width, 64)
	if err != nil {
		log.Debugf("解析链路宽度失败: %q, 错误: %v", width, err)
		return 0
	}
	return value
}
