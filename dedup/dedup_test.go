package dedup

import (
	"sync"
	"testing"
	"time"

	"github.com/898601566/sinCommon/async"
)

// testConfig 返回使用临时目录隔离文件缓存的测试配置
// 避免测试写入共享的 runtime/ 目录，导致下次运行读到残留数据（测试自污染）
func testConfig(tb testing.TB) Config {
	tb.Helper()
	cfg := DefaultConfig()
	cfg.FileCacheDir = tb.TempDir()
	// Cleanup 按 LIFO 执行：本清理先于 TempDir 的 RemoveAll 运行，
	// 等待异步持久化任务排空，避免后台写缓存与目录删除产生竞争（Windows 上表现为删除失败）
	tb.Cleanup(func() { async.GetGlobalAsyncManager().Wait() })
	return cfg
}

// TestConfig_DefaultConfig 测试默认配置
func TestConfig_DefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.RedisHost != "localhost:6379" {
		t.Errorf("RedisHost 期望 localhost:6379，实际 %s", cfg.RedisHost)
	}
	if cfg.RedisKeyPrefix != "dedup:" {
		t.Errorf("RedisKeyPrefix 期望 dedup:，实际 %s", cfg.RedisKeyPrefix)
	}
	if cfg.FileCacheDir != "runtime" {
		t.Errorf("FileCacheDir 期望 runtime，实际 %s", cfg.FileCacheDir)
	}
	if cfg.PeriodHours != 4 {
		t.Errorf("PeriodHours 期望 4，实际 %d", cfg.PeriodHours)
	}
	if cfg.Capacity != 9 {
		t.Errorf("Capacity 期望 9，实际 %d", cfg.Capacity)
	}
}

// TestConfig_Validate 测试配置验证
func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"默认配置", DefaultConfig(), false},
		{"零值自动填充", Config{}, false},
		{"有效周期1", Config{PeriodHours: 1, Capacity: 10}, false},
		{"有效周期2", Config{PeriodHours: 2, Capacity: 10}, false},
		{"有效周期4", Config{PeriodHours: 4, Capacity: 10}, false},
		{"有效周期12", Config{PeriodHours: 12, Capacity: 10}, false},
		{"有效周期24", Config{PeriodHours: 24, Capacity: 10}, false},
		{"无效周期5", Config{PeriodHours: 5, Capacity: 10}, true},
		{"无效周期7", Config{PeriodHours: 7, Capacity: 10}, true},
		{"无效周期13", Config{PeriodHours: 13, Capacity: 10}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestNewDedupManager 测试创建去重管理器
func TestNewDedupManager(t *testing.T) {
	cfg := testConfig(t)
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatalf("NewDedupManager() error = %v", err)
	}
	if dm == nil {
		t.Fatal("NewDedupManager() 返回 nil")
	}
}

// TestDedupManager_IsContentOnce 测试内容去重
func TestDedupManager_IsContentOnce(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 10
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// 第一次应该返回 true
	if !dm.IsContentOnce("test:key1") {
		t.Error("首次调用应返回 true")
	}

	// 第二次应该返回 false
	if dm.IsContentOnce("test:key1") {
		t.Error("重复调用应返回 false")
	}

	// 不同内容应该返回 true
	if !dm.IsContentOnce("test:key2") {
		t.Error("不同内容应返回 true")
	}
}

// TestDedupManager_MultipleContent 测试多个内容去重
func TestDedupManager_MultipleContent(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 20
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	contents := []string{"key1", "key2", "key3", "key1", "key2", "key4"}
	expected := []bool{true, true, true, false, false, true}

	for i, content := range contents {
		result := dm.IsContentOnce(content)
		if result != expected[i] {
			t.Errorf("第 %d 次调用 IsContentOnce(%s) = %v, 期望 %v", i, content, result, expected[i])
		}
	}
}

// TestDedupManager_Concurrency 测试并发安全性
func TestDedupManager_Concurrency(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 100
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	successCount := make(map[string]int)
	var mu sync.Mutex

	// 并发调用
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := "concurrent:test"
			if dm.IsContentOnce(key) {
				mu.Lock()
				successCount[key]++
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()

	// 应该只有一次成功
	if successCount["concurrent:test"] != 1 {
		t.Errorf("并发去重失败，期望成功 1 次，实际 %d 次", successCount["concurrent:test"])
	}
}

// TestDedupManager_ClearPeriod 测试清空周期
func TestDedupManager_ClearPeriod(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 10
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	period := dm.calculatePeriodKey()

	// 添加一些内容
	dm.IsContentOnce("test:key1")
	dm.IsContentOnce("test:key2")

	// 验证内容已添加
	count := dm.GetPeriodContentCount(period)
	if count != 2 {
		t.Errorf("期望 2 条记录，实际 %d", count)
	}

	// 清空周期
	dm.ClearPeriod(period)

	// 验证已清空
	count = dm.GetPeriodContentCount(period)
	if count != 0 {
		t.Errorf("清空后期望 0 条记录，实际 %d", count)
	}
}

// TestDedupManager_Reset 测试重置
func TestDedupManager_Reset(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 10
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// 添加一些内容
	dm.IsContentOnce("test:key1")
	dm.IsContentOnce("test:key2")

	// 重置
	dm.Reset()

	// 验证可以再次添加
	if !dm.IsContentOnce("test:key1") {
		t.Error("重置后应能再次添加相同内容")
	}
}

// TestDedupManager_Cleanup 测试清理
func TestDedupManager_Cleanup(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 10
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// 添加一些内容
	dm.IsContentOnce("test:key1")
	dm.IsContentOnce("test:key2")

	// 清理所有
	dm.Cleanup(0)

	// 验证已清空
	stats := dm.GetStats()
	if stats["total_entries"].(int) != 0 {
		t.Errorf("清理后期望 0 条记录，实际 %v", stats["total_entries"])
	}
}

// TestDedupManager_GetStats 测试获取统计信息
func TestDedupManager_GetStats(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 10
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// 添加一些内容
	dm.IsContentOnce("test:key1")
	dm.IsContentOnce("test:key2")

	stats := dm.GetStats()

	// 检查必需字段
	requiredFields := []string{"current_period_count", "total_periods", "total_entries", "storage_mode", "period_hours", "current_period"}
	for _, field := range requiredFields {
		if _, ok := stats[field]; !ok {
			t.Errorf("统计信息缺少字段: %s", field)
		}
	}

	// 验证值
	if stats["current_period_count"].(int) != 2 {
		t.Errorf("current_period_count 期望 2，实际 %v", stats["current_period_count"])
	}

	if stats["storage_mode"].(string) != "file" {
		t.Errorf("storage_mode 期望 file，实际 %v", stats["storage_mode"])
	}

	if stats["period_hours"].(int) != 4 {
		t.Errorf("period_hours 期望 4，实际 %v", stats["period_hours"])
	}
}

// TestDedupManager_HasContent 测试检查内容（只读）
func TestDedupManager_HasContent(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 10
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	period := dm.calculatePeriodKey()

	// 添加内容
	dm.IsContentOnce("test:key1")

	// 检查内容
	if !dm.HasContent(period, "test:key1") {
		t.Error("HasContent 应返回 true")
	}

	if dm.HasContent(period, "test:key2") {
		t.Error("HasContent 应返回 false")
	}
}

// TestDedupManager_GetPeriodContentCount 测试获取周期内容数量
func TestDedupManager_GetPeriodContentCount(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 10
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	period := dm.calculatePeriodKey()

	// 初始数量应为 0
	if dm.GetPeriodContentCount(period) != 0 {
		t.Error("初始数量应为 0")
	}

	// 添加内容
	dm.IsContentOnce("test:key1")
	dm.IsContentOnce("test:key2")

	// 数量应为 2
	if dm.GetPeriodContentCount(period) != 2 {
		t.Errorf("数量期望 2，实际 %d", dm.GetPeriodContentCount(period))
	}
}

// TestCalculatePeriodKey 测试周期计算
func TestCalculatePeriodKey(t *testing.T) {
	tests := []struct {
		name        string
		timeStr     string
		periodHours int
		expected    string
	}{
		{"4小时周期-00点", "2024-01-15T00:00:00Z", 4, "2024-01-15-00"},
		{"4小时周期-01点", "2024-01-15T01:59:59Z", 4, "2024-01-15-00"},
		{"4小时周期-04点", "2024-01-15T04:00:00Z", 4, "2024-01-15-04"},
		{"4小时周期-23点", "2024-01-15T23:59:59Z", 4, "2024-01-15-20"},
		{"12小时周期-00点", "2024-01-15T00:00:00Z", 12, "2024-01-15-00"},
		{"12小时周期-11点", "2024-01-15T11:59:59Z", 12, "2024-01-15-00"},
		{"12小时周期-12点", "2024-01-15T12:00:00Z", 12, "2024-01-15-12"},
		{"24小时周期", "2024-01-15T23:59:59Z", 24, "2024-01-15-00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsedTime, err := time.Parse(time.RFC3339, tt.timeStr)
			if err != nil {
				t.Fatal(err)
			}
			result := CalculatePeriodKey(parsedTime, tt.periodHours)
			if result != tt.expected {
				t.Errorf("CalculatePeriodKey() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestConfig_GetExpiration 测试获取过期时间
func TestConfig_GetExpiration(t *testing.T) {
	tests := []struct {
		name     string
		period   int
		expected time.Duration
	}{
		{"1小时周期", 1, 9 * time.Hour},
		{"2小时周期", 2, 18 * time.Hour},
		{"4小时周期", 4, 36 * time.Hour},
		{"12小时周期", 12, 108 * time.Hour},
		{"24小时周期", 24, 216 * time.Hour},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{PeriodHours: tt.period}
			result := cfg.GetExpiration()
			if result != tt.expected {
				t.Errorf("GetExpiration() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestDedupManager_ContentFiltering 测试内容过滤
func TestDedupManager_ContentFiltering(t *testing.T) {
	cfg := testConfig(t)
	cfg.Capacity = 10
	dm, err := NewDedupManager(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// 测试去除前缀逗号
	if !dm.IsContentOnce(",test:key1") {
		t.Error("应去除前缀逗号")
	}

	// 测试去除后缀换行符
	if !dm.IsContentOnce("test:key2\n") {
		t.Error("应去除后缀换行符")
	}

	// 验证去重生效
	if dm.IsContentOnce("test:key1") {
		t.Error("已过滤的内容应该被去重")
	}
}

// BenchmarkDedupManager_IsContentOnce 基准测试
func BenchmarkDedupManager_IsContentOnce(b *testing.B) {
	cfg := testConfig(b)
	cfg.Capacity = 1000
	dm, _ := NewDedupManager(cfg)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dm.IsContentOnce("bench::test:key")
	}
}
