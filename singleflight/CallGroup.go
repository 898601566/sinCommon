// Package singleFlight 实现 singleFlight 模式，用于防止缓存击穿
package singleFlight

import (
	"fmt"
	"sync"
	"time"

	xsync "golang.org/x/sync/singleflight"
)

// Callback 定义回调函数类型
type Callback func() (any, error)

// CallGroup 管理不同 key 的调用，防止缓存击穿
type CallGroup struct {
	group xsync.Group // 底层 singleFlight 组
	calls sync.Map    // key -> call 映射，用于跟踪正在进行的调用
}

// ==================== 核心方法 ====================

// trackCall 包装回调，实现调用生命周期跟踪
// 流程：入口记录 in-flight 调用 -> 回调完成后发布完整调用信息 -> 调用方在结果就绪后移除记录
// 返回：适配后的回调，以及调用结束后的清理函数
func (group *CallGroup) trackCall(key string, startTime time.Time, callback Callback) (func() (any, error), func()) {
	// 记录 in-flight 调用（endTime 零值表示进行中）
	group.calls.Store(key, &Call{startTime: startTime})

	adapter := func() (any, error) {
		res, err := callback()
		// 发布完整调用信息（新对象，发布后不再修改，避免数据竞争）
		group.calls.Store(key, &Call{
			startTime: startTime,
			endTime:   time.Now(),
			res:       res,
			err:       err,
		})
		return res, err
	}

	return adapter, func() { group.calls.Delete(key) }
}

// Do 执行回调函数，确保同一 key 在同一时间只有一个调用在执行
func (group *CallGroup) Do(key string, callback Callback) (any, error) {
	adapter, done := group.trackCall(key, time.Now(), callback)

	// 调用底层 singleFlight，忽略 shared 值（保持向后兼容）
	// 标准库返回顺序: (v any, err error, shared bool)
	result, err, _ := group.group.Do(key, adapter)
	done()

	return result, err
}

// DoEx 执行回调函数，返回是否共享了结果（扩展版本）
func (group *CallGroup) DoEx(key string, callback Callback) (any, error, bool) {
	adapter, done := group.trackCall(key, time.Now(), callback)

	// 调用底层 singleFlight，返回 shared 值
	// 标准库返回顺序: (v any, err error, shared bool)
	result, err, shared := group.group.Do(key, adapter)
	done()

	return result, err, shared
}

// DoChan 与 Do 类似，但通过 channel 返回结果
func (group *CallGroup) DoChan(key string, callback Callback) <-chan Result {
	adapter, done := group.trackCall(key, time.Now(), callback)

	// 调用底层 DoChan
	resultCh := group.group.DoChan(key, adapter)

	// 创建输出 channel
	ch := make(chan Result, 1)

	go func() {
		result := <-resultCh
		ch <- Result{
			Val:    result.Val,
			Err:    result.Err,
			Shared: result.Shared,
		}
		close(ch)
		done() // 结果就绪后移除 in-flight 记录
	}()

	return ch
}

// ==================== 辅助类型和方法 ====================

// Result 表示 DoChan 的返回结果
type Result struct {
	Val    any   // 调用返回的值
	Err    error // 调用返回的错误
	Shared bool  // 结果是否被多个调用者共享
}

// Forget 主动删除某个 key 的调用记录
func (group *CallGroup) Forget(key string) {
	group.group.Forget(key)
	group.calls.Delete(key)
}

// Size 返回当前正在进行的调用数量
func (group *CallGroup) Size() int {
	size := 0
	group.calls.Range(func(key, value any) bool {
		size++
		return true
	})
	return size
}

// Keys 返回当前正在进行的所有 key
func (group *CallGroup) Keys() []string {
	keys := make([]string, 0)
	group.calls.Range(func(key, value any) bool {
		keys = append(keys, key.(string))
		return true
	})
	return keys
}

// GetCall 获取指定 key 正在进行的调用信息
// 注意：调用完成后记录会被移除，此时返回 nil
func (group *CallGroup) GetCall(key string) *Call {
	value, ok := group.calls.Load(key)
	if !ok {
		return nil
	}
	return value.(*Call)
}

// DoWithTimeout 带超时的 Do 调用
func (group *CallGroup) DoWithTimeout(key string, callback Callback, timeout time.Duration) (any, error) {
	type result struct {
		val any
		err error
	}

	resultCh := make(chan result, 1)
	adapter, done := group.trackCall(key, time.Now(), callback)

	go func() {
		// 标准库返回顺序: (v any, err error, shared bool)
		val, err, _ := group.group.Do(key, adapter)
		resultCh <- result{
			val: val,
			err: err,
		}
		done() // 本调用结束，移除 in-flight 记录
	}()

	select {
	case res := <-resultCh:
		return res.val, res.err
	case <-time.After(timeout):
		done() // 超时放弃等待，同样移除本调用者的记录（回调可能仍在执行）
		return nil, fmt.Errorf("singleFlight 调用超时: key=%s, timeout=%v", key, timeout)
	}
}

// DoWithTimeoutEx 带超时的 Do 调用（扩展版本）
func (group *CallGroup) DoWithTimeoutEx(key string, callback Callback, timeout time.Duration) (any, error, bool) {
	type result struct {
		val    any
		err    error
		shared bool
	}

	resultCh := make(chan result, 1)
	adapter, done := group.trackCall(key, time.Now(), callback)

	go func() {
		// 标准库返回顺序: (v any, err error, shared bool)
		val, err, shared := group.group.Do(key, adapter)
		resultCh <- result{
			val:    val,
			err:    err,
			shared: shared,
		}
		done() // 本调用结束，移除 in-flight 记录
	}()

	select {
	case res := <-resultCh:
		return res.val, res.err, res.shared
	case <-time.After(timeout):
		done() // 超时放弃等待，同样移除本调用者的记录（回调可能仍在执行）
		return nil, fmt.Errorf("singleFlight 调用超时: key=%s, timeout=%v", key, timeout), false
	}
}

// Wait 等待所有正在进行的调用完成
func (group *CallGroup) Wait() {
	for {
		if group.Size() == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
