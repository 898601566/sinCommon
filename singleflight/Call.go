// Package singleFlight 实现 singleFlight 模式，用于防止缓存击穿
package singleFlight

import (
	"sync"
	"time"
)

// Call 表示一个正在进行的或已完成的调用
type Call struct {
	waitGroup sync.WaitGroup // 等待组，用于同步多个并发请求
	res       any            // 调用结果（成功时返回）
	err       error          // 调用错误（失败时返回）
	startTime time.Time      // 调用开始时间，用于计算耗时
	endTime   time.Time      // 调用结束时间，零值表示调用未完成
}

// ==================== Call 方法 ====================
// Result 返回调用的结果和错误
func (c *Call) Result() (any, error) {
	return c.res, c.err
}

// Duration 返回调用的耗时
func (c *Call) Duration() time.Duration {
	if c.endTime.IsZero() {
		// 调用仍在进行中
		return time.Since(c.startTime)
	}
	return c.endTime.Sub(c.startTime)
}

// Done 返回调用是否已完成
func (c *Call) Done() bool {
	return !c.endTime.IsZero()
}
