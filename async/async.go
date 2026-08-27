package async

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// AsyncManager 异步任务管理器
// 管理和控制所有异步任务的执行，防止 goroutine 泄漏

var (
	// 全局异步管理器
	globalAsyncMgr *AsyncManager
	asyncMgrOnce   sync.Once
)

// GetGlobalAsyncManager 获取全局异步管理器
func GetGlobalAsyncManager() *AsyncManager {
	asyncMgrOnce.Do(func() {
		globalAsyncMgr = NewAsyncManager(50) // 默认最大 50 个并发
	})
	return globalAsyncMgr
}

// AsyncManager 异步任务管理器
type AsyncManager struct {
	ctx             context.Context
	cancel          context.CancelFunc
	wg              sync.WaitGroup
	sem             chan struct{} // 信号量，限制并发数
	maxGoroutineNum int
	totalTasks      int64
	activeTasks     int64
	completedTasks  int64
}

// NewAsyncManager 创建异步任务管理器
func NewAsyncManager(maxGoroutineNum int) *AsyncManager {
	if maxGoroutineNum <= 0 {
		maxGoroutineNum = 10 // 默认值
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &AsyncManager{
		ctx:             ctx,
		cancel:          cancel,
		sem:             make(chan struct{}, maxGoroutineNum),
		maxGoroutineNum: maxGoroutineNum,
	}
}

// Go 异步执行任务
func (am *AsyncManager) Go(fn func()) {
	// 增加总任务计数
	atomic.AddInt64(&am.totalTasks, 1)
	atomic.AddInt64(&am.activeTasks, 1)

	am.wg.Add(1)

	go func() {
		defer func() {
			// 减少活跃任务计数
			atomic.AddInt64(&am.activeTasks, -1)
			// 增加完成任务计数
			atomic.AddInt64(&am.completedTasks, 1)
			am.wg.Done()
		}()

		// 使用 select 实现超时和取消控制
		select {
		case am.sem <- struct{}{}:
			// 获取信号量成功，执行任务
			defer func() { <-am.sem }()

			// 执行任务
			fn()

		case <-am.ctx.Done():
			// 管理器已关闭，放弃执行
			return
		}
	}()
}

// GoWithContext 带上下文的异步执行
func (am *AsyncManager) GoWithContext(fn func(context.Context), timeout time.Duration) {
	am.Go(func() {
		ctx := am.ctx

		// 如果设置了超时
		if timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}

		// 执行任务
		fn(ctx)
	})
}

// Shutdown 优雅关闭
func (am *AsyncManager) Shutdown(timeout time.Duration) error {
	// 取消所有新任务
	am.cancel()

	// 创建一个 channel 来通知等待完成
	done := make(chan struct{})
	go func() {
		am.wg.Wait()
		close(done)
	}()

	// 等待所有任务完成或超时
	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		// 超时，强制返回
		active := atomic.LoadInt64(&am.activeTasks)
		return fmt.Errorf("异步任务关闭超时，仍有 %d 个任务在执行", active)
	}
}

// GetStats 获取统计信息
func (am *AsyncManager) GetStats() map[string]any {
	total := atomic.LoadInt64(&am.totalTasks)
	active := atomic.LoadInt64(&am.activeTasks)
	completed := atomic.LoadInt64(&am.completedTasks)

	return map[string]any{
		"total_tasks":     total,
		"active_tasks":    active,
		"completed_tasks": completed,
		"max_goroutines":  am.maxGoroutineNum,
		"goroutines":      runtime.NumGoroutine(),
	}
}

// IsActive 检查管理器是否活跃
func (am *AsyncManager) IsActive() bool {
	select {
	case <-am.ctx.Done():
		return false
	default:
		return true
	}
}

// Wait 等待所有任务完成
func (am *AsyncManager) Wait() {
	am.wg.Wait()
}

// GetMaxGoroutineNum 获取最大并发数
func (am *AsyncManager) GetMaxGoroutineNum() int {
	return am.maxGoroutineNum
}
