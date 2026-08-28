package async

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

var (
	// globalAsyncMgr 全局异步管理器（进程级单例）
	globalAsyncMgr *AsyncManager
	asyncMgrOnce   sync.Once
)

// GetGlobalAsyncManager 获取全局异步管理器
// 首次调用时创建，默认最大 50 个并发；整个进程共享同一个实例
// 适合零散的异步任务（如通知发送、日志落盘），需要独立并发控制时用 NewAsyncManager
func GetGlobalAsyncManager() *AsyncManager {
	asyncMgrOnce.Do(func() {
		globalAsyncMgr = NewAsyncManager(50) // 默认最大 50 个并发
	})
	return globalAsyncMgr
}

// AsyncManager 异步任务管理器
// 使用信号量限制并发数，防止 goroutine 泄漏；
// 支持优雅关闭：关闭后排队中的任务被放弃，运行中的任务等待完成
type AsyncManager struct {
	ctx             context.Context    // 生命周期上下文，Shutdown 时取消
	cancel          context.CancelFunc // 取消函数，用于停止接收新任务
	wg              sync.WaitGroup     // 等待所有已提交任务完成
	sem             chan struct{}      // 信号量，限制并发数
	maxGoroutineNum int                // 最大并发 goroutine 数量
	totalTasks      int64              // 累计提交的任务总数（原子操作）
	activeTasks     int64              // 当前活跃（已提交未完成）的任务数（原子操作）
	completedTasks  int64              // 累计已完成的任务数（原子操作）
}

// NewAsyncManager 创建异步任务管理器
// maxGoroutineNum 为最大并发数，<= 0 时使用默认值 10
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
// 流程：更新计数 -> 获取信号量（或因管理器已关闭而放弃）-> 执行任务 -> 释放信号量
//
// 注意：
//   - 并发达到上限时任务在信号量上排队等待，不会丢失
//   - Shutdown 之后提交的任务会被静默放弃（计入总数但不执行）
//   - 任务函数内部的 panic 会导致进程崩溃，请在任务内自行 recover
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
// timeout 后上下文被取消，任务函数可通过 ctx.Done() 感知并自行退出
//
// 注意：超时不会强制终止 goroutine，任务函数需要监听 ctx 并及时返回，
// 否则对应的 goroutine 会一直运行到函数自然结束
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
// 流程：取消上下文（停止接收新任务）-> 等待已提交任务完成 -> 超时则返回错误
//
// 返回值：所有任务正常完成返回 nil；超时返回错误并提示仍在执行的任务数
// 注意：超时后并不会强制终止运行中的任务，它们仍会自然执行完毕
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
// 返回字段：total_tasks（累计提交）、active_tasks（活跃中）、
// completed_tasks（已完成）、max_goroutines（并发上限）、
// goroutines（当前进程总 goroutine 数，含运行时自身）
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
// Shutdown 之后返回 false（不再接收新任务）
func (am *AsyncManager) IsActive() bool {
	select {
	case <-am.ctx.Done():
		return false
	default:
		return true
	}
}

// Wait 阻塞等待所有已提交任务完成
// 注意：如果不断有新任务提交，本方法可能长时间不返回；
// 等待排队任务期间提交的新任务同样会被计入等待
func (am *AsyncManager) Wait() {
	am.wg.Wait()
}

// GetMaxGoroutineNum 获取最大并发数
func (am *AsyncManager) GetMaxGoroutineNum() int {
	return am.maxGoroutineNum
}
