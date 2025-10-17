package gpu

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"

	log "github.com/sirupsen/logrus"
)

// ScanGPUsWithNvidiaSMI 使用 nvidia-smi 扫描所有 GPU 并返回基线清单
func ScanGPUsWithNvidiaSMI() ([]ExpectedGPU, error) {
	cmd := exec.Command("nvidia-smi", "--query-gpu=index,uuid,pci.bus_id,name", "--format=csv,noheader,nounits")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("nvidia-smi 执行失败: %w, 输出: %s", err, string(output))
	}

	var gpus []ExpectedGPU
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		if len(parts) < 4 {
			log.Warnf("跳过格式错误的行: %s", line)
			continue
		}

		gpu := ExpectedGPU{
			Index:    strings.TrimSpace(parts[0]),
			UUID:     strings.TrimSpace(parts[1]),
			PCIBusID: strings.TrimSpace(parts[2]),
			Model:    strings.TrimSpace(parts[3]),
		}
		gpus = append(gpus, gpu)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取 nvidia-smi 输出失败: %w", err)
	}

	log.Infof("nvidia-smi 扫描到 %d 张 GPU", len(gpus))
	return gpus, nil
}

// CheckNvidiaSMIErrors 检查 nvidia-smi 输出中是否包含错误信息
func CheckNvidiaSMIErrors() (*NvidiaSMIErrorStatus, error) {
	cmd := exec.Command("nvidia-smi")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("nvidia-smi 执行失败: %w, 输出: %s", err, string(output))
	}

	status := &NvidiaSMIErrorStatus{
		HasError:   false,
		ErrorLines: []string{},
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text()
		// 检查行中是否包含 ERR（不区分大小写）
		if strings.Contains(strings.ToUpper(line), "ERR") {
			status.HasError = true
			status.ErrorLines = append(status.ErrorLines, strings.TrimSpace(line))
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取 nvidia-smi 输出失败: %w", err)
	}

	if status.HasError {
		log.Warnf("nvidia-smi 检测到错误，共 %d 行包含 ERR", len(status.ErrorLines))
	}

	return status, nil
}

// GetGPULinkWidth 获取所有 GPU 的 PCIe Link Width 信息
func GetGPULinkWidth() ([]GPUInfo, error) {
	cmd := exec.Command("nvidia-smi", "-q")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("nvidia-smi -q 执行失败: %w, 输出: %s", err, string(output))
	}

	var gpus []GPUInfo
	var currentGPU *GPUInfo
	var inLinkWidthSection bool

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text()
		trimmedLine := strings.TrimSpace(line)

		// 检测新 GPU 段落开始
		if strings.HasPrefix(trimmedLine, "GPU ") && strings.Contains(trimmedLine, ":") {
			// 保存上一个 GPU（如果存在）
			if currentGPU != nil {
				gpus = append(gpus, *currentGPU)
			}
			// 初始化新的 GPU（暂时不提取 PCI Bus ID，等待后续从 "Bus Id" 字段提取）
			currentGPU = &GPUInfo{}
			inLinkWidthSection = false
			continue
		}

		if currentGPU == nil {
			continue
		}

		// 提取 Bus Id（这是标准的 PCI Bus ID，格式与 nvidia-smi --query-gpu 一致）
		if strings.Contains(trimmedLine, "Bus Id") && strings.Contains(trimmedLine, ":") && !strings.Contains(trimmedLine, "GPU") {
			parts := strings.Split(trimmedLine, ":")
			if len(parts) >= 2 {
				// Bus Id 格式如 "00000000:18:00.0"
				busID := strings.TrimSpace(strings.Join(parts[1:], ":"))
				currentGPU.PCIBusID = busID
				log.Debugf("GPU 提取 Bus Id: %q", busID)
			}
		}

		// 提取 GPU Index（从 Minor Number）
		if strings.Contains(trimmedLine, "Minor Number") && strings.Contains(trimmedLine, ":") {
			parts := strings.Split(trimmedLine, ":")
			if len(parts) == 2 {
				currentGPU.Index = strings.TrimSpace(parts[1])
			}
		}

		// 提取 GPU UUID
		if strings.Contains(trimmedLine, "GPU UUID") && strings.Contains(trimmedLine, ":") {
			parts := strings.Split(trimmedLine, ":")
			if len(parts) >= 2 {
				currentGPU.UUID = strings.TrimSpace(strings.Join(parts[1:], ":"))
			}
		}

		// 提取 Product Name
		if strings.Contains(trimmedLine, "Product Name") && strings.Contains(trimmedLine, ":") {
			parts := strings.Split(trimmedLine, ":")
			if len(parts) == 2 {
				currentGPU.Model = strings.TrimSpace(parts[1])
			}
		}

		// 检测 Link Width 段落（直接匹配 "Link Width"）
		if trimmedLine == "Link Width" {
			inLinkWidthSection = true
			continue
		}

		// 在 Link Width 段落中提取 Max 和 Current
		if inLinkWidthSection {
			// Max 只匹配 "Max                       : 16x" 这种格式，不匹配 "Device Max", "Host Max"
			if trimmedLine == "Max" || (strings.HasPrefix(trimmedLine, "Max") && strings.Contains(trimmedLine, ":") && !strings.Contains(trimmedLine, "Device") && !strings.Contains(trimmedLine, "Host")) {
				parts := strings.Split(trimmedLine, ":")
				if len(parts) >= 2 {
					maxValue := strings.TrimSpace(parts[len(parts)-1])
					if maxValue != "" && maxValue != "N/A" && maxValue != "N/A N/A" {
						currentGPU.LinkWidth.Max = maxValue
						log.Debugf("GPU %s: 解析到 Max Link Width = %q", currentGPU.PCIBusID, maxValue)
					}
				}
			}
			// Current 只匹配 "Current                   : 16x" 这种格式，不匹配 "Device Current"
			if trimmedLine == "Current" || (strings.HasPrefix(trimmedLine, "Current") && strings.Contains(trimmedLine, ":") && !strings.Contains(trimmedLine, "Device")) {
				parts := strings.Split(trimmedLine, ":")
				if len(parts) >= 2 {
					currentValue := strings.TrimSpace(parts[len(parts)-1])
					if currentValue != "" && currentValue != "N/A" && currentValue != "N/A N/A" {
						currentGPU.LinkWidth.Current = currentValue
						log.Debugf("GPU %s: 解析到 Current Link Width = %q", currentGPU.PCIBusID, currentValue)
					}
				}
				// Current 通常是 Link Width 段落的最后一个字段
				inLinkWidthSection = false
			}
			// 如果遇到其他不缩进的段落标题，退出 Link Width 段落
			if !strings.HasPrefix(line, "        ") && !strings.HasPrefix(line, "\t\t") && trimmedLine != "" && !strings.Contains(trimmedLine, ":") {
				inLinkWidthSection = false
			}
		}
	}

	// 保存最后一个 GPU
	if currentGPU != nil {
		gpus = append(gpus, *currentGPU)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取 nvidia-smi -q 输出失败: %w", err)
	}

	// 统计有效的链路宽度信息数量
	validCount := 0
	for _, gpu := range gpus {
		if gpu.LinkWidth.Max != "" && gpu.LinkWidth.Current != "" {
			validCount++
		} else {
			log.Debugf("GPU %s (Index: %s, PCI: %s) 缺少链路宽度信息: Max=%q, Current=%q",
				gpu.Index, gpu.Index, gpu.PCIBusID, gpu.LinkWidth.Max, gpu.LinkWidth.Current)
		}
	}

	log.Infof("成功获取 %d 张 GPU 的信息，其中 %d 张有有效的 Link Width 数据", len(gpus), validCount)

	// 如果没有任何有效数据，输出警告
	if validCount == 0 && len(gpus) > 0 {
		log.Warnf("未能从任何 GPU 获取 Link Width 信息，可能的原因：1) NVIDIA 驱动不支持此功能 2) nvidia-smi 输出格式不同")
	}

	return gpus, nil
}
