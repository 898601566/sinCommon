package dedup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestGetRecentPeriods 测试获取最近周期功能
func TestGetRecentPeriods(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PeriodHours = 4 // 4小时周期

	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatalf("创建 DedupManager 失败: %v", err)
	}

	recentPeriods := dm.getRecentPeriods()

	// 验证返回的周期数量
	if len(recentPeriods) != maxFileCachePeriods {
		t.Errorf("getRecentPeriods() 返回 %d 个周期，期望 %d", len(recentPeriods), maxFileCachePeriods)
	}

	// 验证周期格式
	for period := range recentPeriods {
		if len(period) != 13 { // YYYY-MM-DD-HH
			t.Errorf("周期格式错误: %s", period)
		}
	}

	t.Logf("✓ getRecentPeriods() 正常，返回 %d 个周期", len(recentPeriods))
}

// TestSaveToFileCacheWithFiltering 测试文件缓存过滤功能
func TestSaveToFileCacheWithFiltering(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()
	cfg := DefaultConfig()
	cfg.PeriodHours = 4
	cfg.FileCacheDir = tmpDir
	cfg.FileCacheName = "test_cache.json"

	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatalf("创建 DedupManager 失败: %v", err)
	}

	// 模拟添加多个周期的数据
	now := time.Now()
	for i := 0; i < 25; i++ { // 添加 25 个周期的数据（超过 maxFileCachePeriods = 18）
		periodTime := now.Add(-time.Duration(i*cfg.PeriodHours) * time.Hour)
		periodKey := calculatePeriodKeyAt(periodTime, cfg.PeriodHours)

		dm.mutex.Lock()
		if dm.diary[periodKey] == nil {
			dm.diary[periodKey] = make(map[string]bool)
		}
		dm.diary[periodKey]["test_content"] = true
		dm.mutex.Unlock()
	}

	t.Logf("添加了 25 个周期的数据")

	// 调用异步保存
	dm.saveToFileCacheAsync()
	time.Sleep(100 * time.Millisecond) // 等待异步保存完成

	// 读取文件验证
	cachePath := filepath.Join(tmpDir, cfg.FileCacheName)
	data, err := os.ReadFile(cachePath)
	if err != nil {
		t.Fatalf("读取缓存文件失败: %v", err)
	}

	var cache fileCacheData
	if err := json.Unmarshal(data, &cache); err != nil {
		t.Fatalf("解析缓存文件失败: %v", err)
	}

	// 验证保存的周期数量不超过限制
	if len(cache.Data) > maxFileCachePeriods {
		t.Errorf("保存了 %d 个周期，超过最大限制 %d", len(cache.Data), maxFileCachePeriods)
	}

	// 验证只有最近的周期被保存
	recentPeriods := dm.getRecentPeriods()
	for period := range cache.Data {
		if !recentPeriods[period] {
			t.Errorf("保存了过期的周期: %s", period)
		}
	}

	t.Logf("✓ 文件缓存过滤正常，保存了 %d 个周期（限制 %d）", len(cache.Data), maxFileCachePeriods)
}

// TestIsContentOnceUsesAsyncManager 测试 IsContentOnce 使用 AsyncManager
func TestIsContentOnceUsesAsyncManager(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PeriodHours = 4
	cfg.FileCacheDir = t.TempDir()

	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatalf("创建 DedupManager 失败: %v", err)
	}

	// 验证 AsyncManager 已设置
	if dm.asyncMgr == nil {
		t.Error("AsyncManager 未设置")
	}

	// 测试内容检查
	content := "test_signal_123"
	first := dm.IsContentOnce(content)
	if !first {
		t.Error("首次检查应该返回 true")
	}

	second := dm.IsContentOnce(content)
	if second {
		t.Error("第二次检查应该返回 false")
	}

	// 等待异步操作完成
	time.Sleep(200 * time.Millisecond)

	t.Log("✓ IsContentOnce 使用 AsyncManager 正常")
}

// TestClearPeriodUsesAsyncManager 测试 ClearPeriod 使用 AsyncManager
func TestClearPeriodUsesAsyncManager(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PeriodHours = 4
	cfg.FileCacheDir = t.TempDir()

	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatalf("创建 DedupManager 失败: %v", err)
	}

	// 添加一些数据
	periodKey := dm.calculatePeriodKey()
	dm.mutex.Lock()
	dm.diary[periodKey] = map[string]bool{"content1": true, "content2": true}
	dm.mutex.Unlock()

	// 清空周期
	dm.ClearPeriod(periodKey)

	// 等待异步操作完成
	time.Sleep(200 * time.Millisecond)

	// 验证已清空
	dm.mutex.RLock()
	_, exists := dm.diary[periodKey]
	dm.mutex.RUnlock()

	if exists {
		t.Error("周期应该已被清空")
	}

	t.Log("✓ ClearPeriod 使用 AsyncManager 正常")
}

// TestCleanupUsesAsyncManager 测试 Cleanup 使用 AsyncManager
func TestCleanupUsesAsyncManager(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PeriodHours = 4
	cfg.FileCacheDir = t.TempDir()

	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatalf("创建 DedupManager 失败: %v", err)
	}

	// 添加多个周期的数据
	now := time.Now()
	for i := 0; i < 10; i++ {
		periodTime := now.Add(-time.Duration(i*cfg.PeriodHours) * time.Hour)
		periodKey := calculatePeriodKeyAt(periodTime, cfg.PeriodHours)

		dm.mutex.Lock()
		if dm.diary[periodKey] == nil {
			dm.diary[periodKey] = make(map[string]bool)
		}
		dm.diary[periodKey]["content"] = true
		dm.mutex.Unlock()
	}

	// 清理，只保留最近 3 个周期
	dm.Cleanup(3)

	// 等待异步操作完成
	time.Sleep(200 * time.Millisecond)

	// 验证只剩下 3 个周期
	dm.mutex.RLock()
	periodCount := len(dm.diary)
	dm.mutex.RUnlock()

	if periodCount != 3 {
		t.Errorf("清理后应该有 3 个周期，实际: %d", periodCount)
	}

	t.Log("✓ Cleanup 使用 AsyncManager 正常")
}

// TestMaxFileCachePeriodsConstant 测试常量值
func TestMaxFileCachePeriodsConstant(t *testing.T) {
	if maxFileCachePeriods != 18 {
		t.Errorf("maxFileCachePeriods 应该是 18，实际: %d", maxFileCachePeriods)
	}
	t.Logf("✓ maxFileCachePeriods = %d (4小时周期 x 18 = 3天)", maxFileCachePeriods)
}

// BenchmarkGetRecentPeriods 性能测试
func BenchmarkGetRecentPeriods(b *testing.B) {
	cfg := DefaultConfig()
	dm, _ := NewDedupManager(cfg)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dm.getRecentPeriods()
	}
}

// BenchmarkIsContentOnce 性能测试
func BenchmarkIsContentOnce(b *testing.B) {
	cfg := DefaultConfig()
	cfg.FileCacheDir = b.TempDir()
	dm, _ := NewDedupManager(cfg)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dm.IsContentOnce("benchmark_content")
	}
}
