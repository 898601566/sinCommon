package sinhttp

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sort"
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
	// 使用本地 httptest 服务器，避免测试依赖外网（受限环境下会因连接超时而极慢）
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	// 记录初始goroutine数量（在创建测试服务器之后，避免计入服务器自身的goroutine）
	initialGoroutineNum := runtime.NumGoroutine()
	t.Logf("初始 goroutine 数量: %d", initialGoroutineNum)

	// 执行多次HTTP请求
	for i := 0; i < 10; i++ {
		_ = Get(srv.URL) // 忽略结果，只测试连接管理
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
	// 按 key 排序输出，保证示例输出稳定（map 遍历顺序是随机的）
	keys := make([]string, 0, len(stats))
	for k := range stats {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	fmt.Println("HTTP连接池配置:")
	for _, k := range keys {
		fmt.Printf("  %s: %v\n", k, stats[k])
	}
	// Output:
	// HTTP连接池配置:
	//   dial_timeout: 15s
	//   force_http2: false
	//   idle_conn_timeout: 30s
	//   max_conns_per_host: 20
	//   max_idle_conns: 100
	//   max_idle_conns_per_host: 10
	//   response_header_timeout: 5s
}
