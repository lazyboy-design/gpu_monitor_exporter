package gpu

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	log "github.com/sirupsen/logrus"
)

// lspci 输出样例: "18:00.0 3D controller: NVIDIA Corporation Device 2324 (rev a1)"
var lspciRegex = regexp.MustCompile(`^([0-9a-fA-F]{2}:[0-9a-fA-F]{2}\.[0-9a-fA-F]).*\(rev\s+([a-zA-Z0-9]+)\)`)

// ScanPCIDevices 使用 lspci 扫描当前所有 NVIDIA PCI 设备
func ScanPCIDevices() (map[string]PCIDevice, error) {
	cmd := exec.Command("lspci")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("lspci 执行失败: %w, 输出: %s", err, string(output))
	}

	devices := make(map[string]PCIDevice)
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	for scanner.Scan() {
		line := scanner.Text()
		// 只处理包含 nvidia 的行（不区分大小写）
		if !strings.Contains(strings.ToLower(line), "nvidia") {
			continue
		}

		matches := lspciRegex.FindStringSubmatch(line)
		if matches != nil && len(matches) >= 3 {
			busID := strings.ToLower(matches[1])    // 统一为小写
			revision := strings.ToLower(matches[2]) // 统一为小写

			devices[busID] = PCIDevice{
				BusID:    busID,
				Revision: revision,
			}
			log.Debugf("检测到 PCI 设备: %s, revision: %s", busID, revision)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取 lspci 输出失败: %w", err)
	}

	log.Infof("lspci 扫描到 %d 个 NVIDIA 设备", len(devices))
	return devices, nil
}

// NormalizePCIBusID 将 PCI Bus ID 归一化为短格式（去除域前缀，统一小写）
// 输入: "00000000:18:00.0" 或 "18:00.0"
// 输出: "18:00.0"
func NormalizePCIBusID(busID string) string {
	busID = strings.ToLower(strings.TrimSpace(busID))

	// 检查是否包含域前缀
	// nvidia-smi 输出格式: "00000000:18:00.0" (8位域)
	// lspci 输出格式: "18:00.0" (无域) 或 "0000:18:00.0" (4位域)

	// 找到第一个冒号的位置
	idx := strings.Index(busID, ":")
	if idx == -1 {
		return busID
	}

	// 如果第一段是 4 位或 8 位十六进制（域），去掉它
	domain := busID[:idx]
	if len(domain) == 4 || len(domain) == 8 {
		// 检查是否全是十六进制字符
		allHex := true
		for _, c := range domain {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				allHex = false
				break
			}
		}
		if allHex {
			// 去掉域前缀
			return busID[idx+1:]
		}
	}

	return busID
}
