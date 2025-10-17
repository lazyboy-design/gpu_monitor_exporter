package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/huangfuzepeng/gpu_monitor_exporter/internal/gpu"
)

func TestStoreOperations(t *testing.T) {
	// 创建临时目录
	tmpDir, err := os.MkdirTemp("", "gpu-monitor-test-*")
	if err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	testFile := filepath.Join(tmpDir, "test-inventory.json")
	store := NewStore(testFile)

	// 测试文件不存在
	if store.Exists() {
		t.Error("新创建的 store 不应该存在文件")
	}

	// 测试保存
	testGPUs := []gpu.ExpectedGPU{
		{
			Index:    "0",
			UUID:     "GPU-test-uuid-1",
			PCIBusID: "00000000:18:00.0",
			Model:    "NVIDIA H800",
		},
		{
			Index:    "1",
			UUID:     "GPU-test-uuid-2",
			PCIBusID: "00000000:1B:00.0",
			Model:    "NVIDIA H800",
		},
	}

	err = store.Save(testGPUs)
	if err != nil {
		t.Fatalf("保存失败: %v", err)
	}

	// 测试文件存在
	if !store.Exists() {
		t.Error("保存后文件应该存在")
	}

	// 测试加载
	loadedGPUs, err := store.Load()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	if len(loadedGPUs) != len(testGPUs) {
		t.Errorf("加载的 GPU 数量不匹配: got %d, want %d", len(loadedGPUs), len(testGPUs))
	}

	for i, gpu := range loadedGPUs {
		if gpu.Index != testGPUs[i].Index {
			t.Errorf("GPU %d Index 不匹配: got %s, want %s", i, gpu.Index, testGPUs[i].Index)
		}
		if gpu.UUID != testGPUs[i].UUID {
			t.Errorf("GPU %d UUID 不匹配: got %s, want %s", i, gpu.UUID, testGPUs[i].UUID)
		}
	}
}
