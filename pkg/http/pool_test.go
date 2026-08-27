package http

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

// TestHTTPConnectionPool 测试连接池配置
func TestHTTPConnectionPool(t *testing.T) {
	stats := GetHTTPStats()

	// 验证配置是否正确
	if stats["max_conns_per_host"] != 20 {
		t.Errorf("MaxConnsPerHost should be 20, got %v", stats["max_conns_per_host"])
	}

	if stats["idle_conn_timeout"] != "30s" {
		t.Errorf("IdleConnTimeout should be 30s, got %v", stats["idle_conn_timeout"])
	}

	if stats["force_http2"] != false {
		t.Errorf("ForceAttemptHTTP2 should be false, got %v", stats["force_http2"])
	}

	if stats["dial_timeout"] != "15s" {
		t.Errorf("DialTimeout should be 15s, got %v", stats["dial_timeout"])
	}

	t.Logf("✅ 连接池配置验证通过:")
	for k, v := range stats {
		t.Logf("   %s: %v", k, v)
	}
}

// TestGoroutineLeak 测试goroutine泄漏
func TestGoroutineLeak(t *testing.T) {
	// 记录初始goroutine数量
	initialGoroutineNum := runtime.NumGoroutine()
	t.Logf("初始 goroutine 数量: %d", initialGoroutineNum)

	// 执行多次HTTP请求
	for i := 0; i < 10; i++ {
		url := "https://www.binance.com/api/v3/uiKlines?symbol=BTCUSDT&interval=1d&limit=10"
		_ = Get(url) // 忽略错误，只测试连接管理
		time.Sleep(100 * time.Millisecond)
	}

	// 等待goroutine清理
	time.Sleep(2 * time.Second)

	// 检查goroutine数量
	finalGoroutineNum := runtime.NumGoroutine()
	t.Logf("最终 goroutine 数量: %d", finalGoroutineNum)

	growth := finalGoroutineNum - initialGoroutineNum
	t.Logf("Goroutine 增长: %d", growth)

	// 允许少量增长（测试框架本身可能创建goroutine）
	if growth > 5 {
		t.Errorf("检测到可能的 goroutine 泄漏: 增长了 %d 个", growth)
	} else {
		t.Logf("✅ 未检测到 goroutine 泄漏")
	}
}

// BenchmarkHTTPGet 基准测试
func BenchmarkHTTPGet(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Get("https://www.binance.com/api/v3/ping")
	}
}

// ExampleGetHTTPStats 示例：获取HTTP统计信息
func ExampleGetHTTPStats() {
	stats := GetHTTPStats()
	fmt.Println("HTTP连接池配置:")
	for k, v := range stats {
		fmt.Printf("  %s: %v\n", k, v)
	}
	// Output:
	// HTTP连接池配置:
	//   max_idle_conns: 100
	//   max_idle_conns_per_host: 10
	//   max_conns_per_host: 20
	//   idle_conn_timeout: 30s
	//   force_http2: false
	//   dial_timeout: 15s
	//   response_header_timeout: 5s
}
