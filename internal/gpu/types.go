package gpu

// ExpectedGPU 表示基线扫描获得的预期GPU信息
type ExpectedGPU struct {
	Index    string `json:"index"`
	UUID     string `json:"uuid"`
	PCIBusID string `json:"pci_bus_id"`
	Model    string `json:"model"`
}

// PCIDevice 表示从 lspci 解析出的 PCI 设备信息
type PCIDevice struct {
	BusID    string // 格式如 "18:00.0"
	Revision string // 格式如 "a1"
}

// NvidiaSMIErrorStatus 表示 nvidia-smi 命令的错误状态
type NvidiaSMIErrorStatus struct {
	HasError   bool     // 是否检测到错误
	ErrorLines []string // 包含 ERR 的行
}

// LinkWidth 表示 PCIe 链路宽度信息
type LinkWidth struct {
	Max     string // 最大链路宽度，如 "16x"
	Current string // 当前链路宽度，如 "16x"
}

// GPUInfo 表示 GPU 的详细信息
type GPUInfo struct {
	Index     string    // GPU 索引
	UUID      string    // GPU UUID
	PCIBusID  string    // PCI Bus ID
	Model     string    // GPU 型号
	LinkWidth LinkWidth // PCIe 链路宽度
}
