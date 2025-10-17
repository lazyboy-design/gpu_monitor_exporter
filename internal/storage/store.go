package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/huangfuzepeng/gpu_monitor_exporter/internal/gpu"
	log "github.com/sirupsen/logrus"
)

// Store 管理 GPU 清单的持久化存储
type Store struct {
	filePath string
}

// NewStore 创建一个新的 Store 实例
func NewStore(filePath string) *Store {
	return &Store{
		filePath: filePath,
	}
}

// Exists 检查清单文件是否存在
func (s *Store) Exists() bool {
	_, err := os.Stat(s.filePath)
	return err == nil
}

// Load 从文件加载 GPU 清单
func (s *Store) Load() ([]gpu.ExpectedGPU, error) {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return nil, fmt.Errorf("读取清单文件失败: %w", err)
	}

	var gpus []gpu.ExpectedGPU
	if err := json.Unmarshal(data, &gpus); err != nil {
		return nil, fmt.Errorf("解析清单文件失败: %w", err)
	}

	log.Infof("从 %s 加载了 %d 张 GPU 的基线清单", s.filePath, len(gpus))
	return gpus, nil
}

// Save 将 GPU 清单保存到文件
func (s *Store) Save(gpus []gpu.ExpectedGPU) error {
	// 确保目录存在
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	data, err := json.MarshalIndent(gpus, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化清单失败: %w", err)
	}

	if err := os.WriteFile(s.filePath, data, 0644); err != nil {
		return fmt.Errorf("写入清单文件失败: %w", err)
	}

	log.Infof("已将 %d 张 GPU 的基线清单保存到 %s", len(gpus), s.filePath)
	return nil
}
