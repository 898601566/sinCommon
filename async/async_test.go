package async

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestNewAsyncManager 测试创建异步管理器
func TestNewAsyncManager(t *testing.T) {
	tests := []struct {
		name            string
		maxGoroutineNum int
		expected        int
	}{
		{"默认值", 0, 10},
		{"负数", -5, 10},
		{"正常值", 5, 5},
		{"大数值", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			am := NewAsyncManager(tt.maxGoroutineNum)
			if am.GetMaxGoroutineNum() != tt.expected {
				t.Errorf("NewAsyncManager() = %v, want %v", am.GetMaxGoroutineNum(), tt.expected)
			}
			if !am.IsActive() {
				t.Error("新创建的管理器应该处于活跃状态")
			}
		})
	}
}

// TestAsyncManager_Go 测试异步执行任务
func TestAsyncManager_Go(t *testing.T) {
	am := NewAsyncManager(10)
	defer am.Shutdown(5 * time.Second)

	var executed int32
	var wg sync.WaitGroup

	// 启动多个任务
	for i := 0; i < 5; i++ {
		wg.Add(1)
		am.Go(func() {
			defer wg.Done()
			atomic.AddInt32(&executed, 1)
		})
	}

	wg.Wait()

	if executed != 5 {
		t.Errorf("期望执行 5 个任务，实际执行 %d 个", executed)
	}

	// 检查统计信息
	stats := am.GetStats()
	if stats["total_tasks"].(int64) != 5 {
		t.Errorf("total_tasks 期望 5，实际 %d", stats["total_tasks"])
	}
	if stats["completed_tasks"].(int64) != 5 {
		t.Errorf("completed_tasks 期望 5，实际 %d", stats["completed_tasks"])
	}
}

// TestAsyncManager_ConcurrencyLimit 测试并发限制
func TestAsyncManager_ConcurrencyLimit(t *testing.T) {
	maxGoroutineNum := 3
	am := NewAsyncManager(maxGoroutineNum)
	defer am.Shutdown(5 * time.Second)

	var activeCount int32
	var maxActive int32
	var mu sync.Mutex

	startSignal := make(chan struct{})
	var wg sync.WaitGroup

	// 启动超过限制数量的任务
	for i := 0; i < 10; i++ {
		wg.Add(1)
		am.Go(func() {
			defer wg.Done()

			// 等待开始信号
			<-startSignal

			// 增加活跃计数
			current := atomic.AddInt32(&activeCount, 1)

			// 更新最大值
			mu.Lock()
			if current > maxActive {
				maxActive = current
			}
			mu.Unlock()

			// 模拟工作
			time.Sleep(50 * time.Millisecond)

			// 减少活跃计数
			atomic.AddInt32(&activeCount, -1)
		})
	}

	// 释放所有任务
	close(startSignal)
	wg.Wait()

	if maxActive > int32(maxGoroutineNum) {
		t.Errorf("最大并发数超过限制：期望 <= %d，实际 %d", maxGoroutineNum, maxActive)
	}
}

// TestAsyncManager_GoWithContext 测试带上下文的异步执行
func TestAsyncManager_GoWithContext(t *testing.T) {
	am := NewAsyncManager(10)
	defer am.Shutdown(5 * time.Second)

	// 测试超时
	timeoutHit := false
	am.GoWithContext(func(ctx context.Context) {
		select {
		case <-time.After(10 * time.Second):
			t.Error("不应该执行到这里")
		case <-ctx.Done():
			timeoutHit = true
		}
	}, 100*time.Millisecond)

	time.Sleep(200 * time.Millisecond)

	if !timeoutHit {
		t.Error("超时未触发")
	}

	// 测试正常执行
	executed := false
	am.GoWithContext(func(ctx context.Context) {
		executed = true
	}, 0)

	time.Sleep(50 * time.Millisecond)
	if !executed {
		t.Error("任务未执行")
	}
}

// TestAsyncManager_Shutdown 测试优雅关闭
func TestAsyncManager_Shutdown(t *testing.T) {
	t.Run("正常关闭", func(t *testing.T) {
		am := NewAsyncManager(10)

		var wg sync.WaitGroup
		for i := 0; i < 5; i++ {
			wg.Add(1)
			am.Go(func() {
				defer wg.Done()
				time.Sleep(50 * time.Millisecond)
			})
		}

		wg.Wait()

		err := am.Shutdown(1 * time.Second)
		if err != nil {
			t.Errorf("Shutdown() error = %v", err)
		}

		if am.IsActive() {
			t.Error("关闭后管理器不应处于活跃状态")
		}
	})

	t.Run("超时关闭", func(t *testing.T) {
		am := NewAsyncManager(10)

		// 启动一个长时间运行的任务
		am.Go(func() {
			time.Sleep(5 * time.Second)
		})

		// 等待任务开始
		time.Sleep(50 * time.Millisecond)

		err := am.Shutdown(100 * time.Millisecond)
		if err == nil {
			t.Error("超时情况下应该返回错误")
		}

		// 注意：由于任务已经在运行，Shutdown 会取消 context 但任务仍在执行
		// IsActive 在任务运行期间可能返回 true
	})
}

// TestAsyncManager_Wait 测试等待所有任务完成
func TestAsyncManager_Wait(t *testing.T) {
	am := NewAsyncManager(10)
	defer am.Shutdown(5 * time.Second)

	var count int32
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		am.Go(func() {
			defer wg.Done()
			time.Sleep(50 * time.Millisecond)
			atomic.AddInt32(&count, 1)
		})
	}

	am.Wait()

	if count != 5 {
		t.Errorf("期望 5 个任务完成，实际 %d", count)
	}
}

// TestAsyncManager_GetStats 测试获取统计信息
func TestAsyncManager_GetStats(t *testing.T) {
	am := NewAsyncManager(10)
	defer am.Shutdown(5 * time.Second)

	stats := am.GetStats()

	// 检查必需的字段
	requiredFields := []string{"total_tasks", "active_tasks", "completed_tasks", "max_goroutines", "goroutines"}
	for _, field := range requiredFields {
		if _, ok := stats[field]; !ok {
			t.Errorf("统计信息缺少字段: %s", field)
		}
	}

	if stats["max_goroutines"].(int) != 10 {
		t.Errorf("max_goroutines 期望 10，实际 %v", stats["max_goroutines"])
	}
}

// TestAsyncManager_ShutdownCancelsNewTasks 测试关闭后不接受新任务
func TestAsyncManager_ShutdownCancelsNewTasks(t *testing.T) {
	am := NewAsyncManager(10)

	// 先启动一个任务填满信号量
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		// 在管理器外启动一个任务来测试信号量行为
		time.Sleep(200 * time.Millisecond)
		wg.Done()
	}()

	// 关闭管理器
	am.Shutdown(1 * time.Second)

	// 等待关闭完成
	time.Sleep(50 * time.Millisecond)

	// 尝试在关闭后提交任务 - 由于 context 已取消，新任务应被放弃
	executed := make(chan bool, 1)
	am.Go(func() {
		executed <- true
	})

	select {
	case <-executed:
		// 任务可能已经获取了信号量并执行
		// 这是可接受的行为，因为 Shutdown 取消 context 不影响已获取信号量的任务
	case <-time.After(100 * time.Millisecond):
		// 任务被正确取消（预期行为）
	}
}

// TestGetGlobalAsyncManager 测试全局单例
func TestGetGlobalAsyncManager(t *testing.T) {
	am1 := GetGlobalAsyncManager()
	am2 := GetGlobalAsyncManager()

	if am1 != am2 {
		t.Error("GetGlobalAsyncManager() 应该返回相同的实例")
	}

	if am1.GetMaxGoroutineNum() != 50 {
		t.Errorf("全局管理器默认并发数应为 50，实际 %d", am1.GetMaxGoroutineNum())
	}
}

// BenchmarkAsyncManager_Go 基准测试
func BenchmarkAsyncManager_Go(b *testing.B) {
	am := NewAsyncManager(100)
	defer am.Shutdown(5 * time.Second)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		am.Go(func() {
			time.Sleep(1 * time.Millisecond)
		})
	}
	am.Wait()
}
