package singleFlight

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// ========== Call 结构体测试 ==========

// TestCallResult 测试 Result() 方法
func TestCallResult(t *testing.T) {
	tests := []struct {
		name  string
		call  *Call
		want  any
		want1 error
	}{
		{
			name: "成功结果",
			call: &Call{
				res: "test result",
				err: nil,
			},
			want:  "test result",
			want1: nil,
		},
		{
			name: "错误结果",
			call: &Call{
				res: nil,
				err: fmt.Errorf("test error"),
			},
			want:  nil,
			want1: fmt.Errorf("test error"),
		},
		{
			name: "有值有错误",
			call: &Call{
				res: "result",
				err: fmt.Errorf("error"),
			},
			want:  "result",
			want1: fmt.Errorf("error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.call.Result()
			if got != tt.want {
				t.Errorf("Result() got = %v, want %v", got, tt.want)
			}
			if got1 == nil && tt.want1 != nil {
				t.Errorf("Result() got1 = %v, want %v", got1, tt.want1)
			} else if got1 != nil && tt.want1 != nil && got1.Error() != tt.want1.Error() {
				t.Errorf("Result() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

// TestCallDuration 测试 Duration() 方法
func TestCallDuration(t *testing.T) {
	t.Run("进行中的调用", func(t *testing.T) {
		call := &Call{
			startTime: time.Now().Add(-100 * time.Millisecond),
			endTime:   time.Time{}, // 未设置，表示进行中
		}

		duration := call.Duration()
		if duration < 100*time.Millisecond {
			t.Errorf("Duration() = %v, want >= 100ms", duration)
		}
	})

	t.Run("已完成的调用", func(t *testing.T) {
		start := time.Now().Add(-200 * time.Millisecond)
		end := time.Now().Add(-100 * time.Millisecond)

		call := &Call{
			startTime: start,
			endTime:   end,
		}

		duration := call.Duration()
		expected := end.Sub(start)

		// 允许 1ms 误差
		if duration < expected-time.Millisecond || duration > expected+time.Millisecond {
			t.Errorf("Duration() = %v, want %v", duration, expected)
		}
	})

	t.Run("零耗时", func(t *testing.T) {
		now := time.Now()
		call := &Call{
			startTime: now,
			endTime:   now,
		}

		duration := call.Duration()
		if duration != 0 {
			t.Errorf("Duration() = %v, want 0", duration)
		}
	})

	t.Run("长时间调用", func(t *testing.T) {
		call := &Call{
			startTime: time.Now().Add(-5 * time.Second),
			endTime:   time.Now().Add(-1 * time.Second),
		}

		duration := call.Duration()
		expected := 4 * time.Second // 大约

		if duration < expected-100*time.Millisecond || duration > expected+100*time.Millisecond {
			t.Errorf("Duration() = %v, want ~%v", duration, expected)
		}
	})
}

// TestCallDone 测试 Done() 方法
func TestCallDone(t *testing.T) {
	tests := []struct {
		name string
		call *Call
		want bool
	}{
		{
			name: "未完成的调用",
			call: &Call{
				startTime: time.Now(),
				endTime:   time.Time{},
			},
			want: false,
		},
		{
			name: "已完成的调用",
			call: &Call{
				startTime: time.Now(),
				endTime:   time.Now(),
			},
			want: true,
		},
		{
			name: "使用零值",
			call: &Call{},
			want: false, // endTime 零值表示调用未完成
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.call.Done(); got != tt.want {
				t.Errorf("Done() = %v, want %v", got, tt.want)
			}
		})
	}
}

// ========== CallGroup.Do() 测试 ==========

// TestDo 测试 Do 方法 - 基本功能
func TestDo(t *testing.T) {
	group := &CallGroup{}

	t.Run("单个调用", func(t *testing.T) {
		callCount := 0
		result, err := group.Do("test_key", func() (any, error) {
			callCount++
			return "result", nil
		})

		if err != nil {
			t.Errorf("Do() error = %v", err)
		}
		if result != "result" {
			t.Errorf("Do() result = %v, want 'result'", result)
		}
		if callCount != 1 {
			t.Errorf("回调应该只调用一次，实际调用 %d 次", callCount)
		}
	})

	t.Run("多个并发调用同一key", func(t *testing.T) {
		callCount := 0
		var mu sync.Mutex
		var wg sync.WaitGroup

		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				result, err := group.Do("concurrent_key", func() (any, error) {
					mu.Lock()
					callCount++
					mu.Unlock()
					time.Sleep(50 * time.Millisecond) // 模拟耗时操作
					return "concurrent_result", nil
				})

				if err != nil {
					t.Errorf("Do() error = %v", err)
				}
				if result != "concurrent_result" {
					t.Errorf("Do() result = %v, want 'concurrent_result'", result)
				}
			}()
		}

		wg.Wait()

		if callCount != 1 {
			t.Errorf("并发调用应该只执行一次回调，实际执行 %d 次", callCount)
		}
	})

	t.Run("不同key应该分别调用", func(t *testing.T) {
		callCount := 0
		var wg sync.WaitGroup

		keys := []string{"key1", "key2", "key3"}
		for _, key := range keys {
			wg.Add(1)
			go func(k string) {
				defer wg.Done()
				group.Do(k, func() (any, error) {
					callCount++
					return k + "_result", nil
				})
			}(key)
		}

		wg.Wait()

		if callCount != 3 {
			t.Errorf("不同key应该分别调用，实际调用 %d 次", callCount)
		}
	})
}

// TestDoWithError 测试 Do 方法返回错误
func TestDoWithError(t *testing.T) {
	group := &CallGroup{}

	t.Run("回调返回错误", func(t *testing.T) {
		expectedErr := fmt.Errorf("test error")
		result, err := group.Do("error_key", func() (any, error) {
			return nil, expectedErr
		})

		if err != expectedErr {
			t.Errorf("Do() error = %v, want %v", err, expectedErr)
		}
		if result != nil {
			t.Errorf("Do() result = %v, want nil", result)
		}
	})

	t.Run("并发错误调用", func(t *testing.T) {
		// 阻塞首个执行者，确保5个调用都处于 in-flight 状态后再放行
		firstEntered := make(chan struct{})
		release := make(chan struct{})
		var once sync.Once
		callCount := 0
		var countMu sync.Mutex
		var wg sync.WaitGroup

		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				result, err := group.Do("error_key", func() (any, error) {
					countMu.Lock()
					callCount++
					countMu.Unlock()
					once.Do(func() { close(firstEntered) })
					<-release
					return nil, fmt.Errorf("concurrent error")
				})

				if err == nil {
					t.Error("应该返回错误")
				}
				if result != nil {
					t.Errorf("Do() result = %v, want nil", result)
				}
			}()
		}

		<-firstEntered
		time.Sleep(50 * time.Millisecond) // 等待其余调用者进入等待队列
		close(release)
		wg.Wait()

		if callCount != 1 {
			t.Errorf("并发中的错误调用应该只执行一次，实际调用 %d 次", callCount)
		}
	})
}

// TestDoWithPanic 测试回调函数 panic 的情况
func TestDoWithPanic(t *testing.T) {
	group := &CallGroup{}

	t.Run("回调panic不影响其他调用", func(t *testing.T) {
		// 第一次调用 panic
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Log("捕获到panic，这是预期的")
				}
			}()
			group.Do("panic_key", func() (any, error) {
				panic("intentional panic")
			})
		}()

		// 第二次调用应该正常工作
		result, err := group.Do("panic_key", func() (any, error) {
			return "recovered", nil
		})

		if err != nil {
			t.Errorf("panic后的调用应该成功，error = %v", err)
		}
		if result != "recovered" {
			t.Errorf("panic后的调用 result = %v, want 'recovered'", result)
		}
	})
}

// ========== CallGroup.DoChan() 测试 ==========

// TestDoChan 测试 DoChan 方法
func TestDoChan(t *testing.T) {
	group := &CallGroup{}

	t.Run("正常调用", func(t *testing.T) {
		ch := group.DoChan("chan_key", func() (any, error) {
			return "chan_result", nil
		})

		select {
		case result := <-ch:
			if result.Err != nil {
				t.Errorf("DoChan() error = %v", result.Err)
			}
			if result.Val != "chan_result" {
				t.Errorf("DoChan() Val = %v, want 'chan_result'", result.Val)
			}
		case <-time.After(1 * time.Second):
			t.Error("DoChan() 超时")
		}
	})

	t.Run("并发DoChan调用", func(t *testing.T) {
		// 阻塞首个执行者，确保5个调用都处于 in-flight 状态后再放行
		firstEntered := make(chan struct{})
		release := make(chan struct{})
		var once sync.Once
		callCount := 0
		var mu sync.Mutex
		var wg sync.WaitGroup

		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ch := group.DoChan("chan_concurrent", func() (any, error) {
					mu.Lock()
					callCount++
					mu.Unlock()
					once.Do(func() { close(firstEntered) })
					<-release
					return "result", nil
				})

				result := <-ch
				if result.Err != nil {
					t.Errorf("DoChan() error = %v", result.Err)
				}
			}()
		}

		<-firstEntered
		time.Sleep(50 * time.Millisecond) // 等待其余调用者进入等待队列
		close(release)
		wg.Wait()

		if callCount != 1 {
			t.Errorf("并发DoChan应该只调用一次，实际调用 %d 次", callCount)
		}
	})

	t.Run("DoChan返回错误", func(t *testing.T) {
		ch := group.DoChan("chan_error", func() (any, error) {
			return nil, fmt.Errorf("chan error")
		})

		select {
		case result := <-ch:
			if result.Err == nil {
				t.Error("应该返回错误")
			}
		case <-time.After(1 * time.Second):
			t.Error("DoChan() 超时")
		}
	})
}

// TestDoChanWithTimeout 测试 DoChan 的超时控制
func TestDoChanWithTimeout(t *testing.T) {
	group := &CallGroup{}

	t.Run("使用select实现超时", func(t *testing.T) {
		ch := group.DoChan("slow_key", func() (any, error) {
			time.Sleep(200 * time.Millisecond)
			return "slow_result", nil
		})

		select {
		case result := <-ch:
			if result.Err != nil {
				t.Errorf("DoChan() error = %v", result.Err)
			}
			t.Logf("快速返回，result = %v", result.Val)
		case <-time.After(50 * time.Millisecond):
			t.Log("超时了（这是预期的）")
		}
	})

	t.Run("正常快速返回", func(t *testing.T) {
		ch := group.DoChan("fast_key", func() (any, error) {
			return "fast_result", nil
		})

		select {
		case result := <-ch:
			if result.Val != "fast_result" {
				t.Errorf("DoChan() Val = %v, want 'fast_result'", result.Val)
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("不应该超时")
		}
	})
}

// ========== CallGroup.Size() 测试 ==========

// TestSize 测试 Size 方法
func TestSize(t *testing.T) {
	group := &CallGroup{}

	t.Run("初始大小为0", func(t *testing.T) {
		if size := group.Size(); size != 0 {
			t.Errorf("Size() = %v, want 0", size)
		}
	})

	t.Run("添加调用", func(t *testing.T) {
		// 启动一些慢调用
		for i := 0; i < 3; i++ {
			go func(key string) {
				group.Do(key, func() (any, error) {
					time.Sleep(100 * time.Millisecond)
					return nil, nil
				})
			}(fmt.Sprintf("size_key_%d", i))
		}

		// 等待一小段时间确保调用已开始
		time.Sleep(10 * time.Millisecond)

		size := group.Size()
		if size < 0 || size > 3 {
			t.Errorf("Size() = %v, want between 0 and 3", size)
		}
	})

	t.Run("调用完成后大小为0", func(t *testing.T) {
		// 等待所有调用完成
		time.Sleep(150 * time.Millisecond)

		if size := group.Size(); size != 0 {
			t.Errorf("Size() = %v, want 0 (所有调用已完成)", size)
		}
	})
}

// ========== CallGroup.Keys() 测试 ==========

// TestKeys 测试 Keys 方法
func TestKeys(t *testing.T) {
	group := &CallGroup{}

	t.Run("空列表", func(t *testing.T) {
		keys := group.Keys()
		if len(keys) != 0 {
			t.Errorf("Keys() = %v, want empty", keys)
		}
	})

	t.Run("获取正在进行的keys", func(t *testing.T) {
		testKeys := []string{"key1", "key2", "key3"}

		// 启动慢调用
		for _, key := range testKeys {
			go group.Do(key, func() (any, error) {
				time.Sleep(100 * time.Millisecond)
				return nil, nil
			})
		}

		// 等待调用开始
		time.Sleep(10 * time.Millisecond)

		keys := group.Keys()
		if len(keys) == 0 || len(keys) > 3 {
			t.Errorf("Keys() length = %v, want between 1 and 3", len(keys))
		}

		// 检查是否包含测试keys
		keyMap := make(map[string]bool)
		for _, k := range keys {
			keyMap[k] = true
		}

		for _, testKey := range testKeys {
			if !keyMap[testKey] {
				t.Logf("Keys() 应该包含 %s", testKey)
			}
		}
	})
}

// ========== CallGroup.Forget() 测试 ==========

// TestForget 测试 Forget 方法
func TestForget(t *testing.T) {
	group := &CallGroup{}

	t.Run("Forget不存在的key", func(t *testing.T) {
		// 不应该panic
		group.Forget("nonexistent_key")
	})

	t.Run("Forget正在进行的调用", func(t *testing.T) {
		callStarted := make(chan bool)
		callCanFinish := make(chan bool)

		go func() {
			group.Do("forget_key", func() (any, error) {
				callStarted <- true
				<-callCanFinish
				return "forgotten", nil
			})
		}()

		// 等待调用开始
		<-callStarted
		time.Sleep(10 * time.Millisecond)

		// 忘记这个key
		group.Forget("forget_key")

		// 允许调用完成
		close(callCanFinish)
		time.Sleep(50 * time.Millisecond)

		// 再次调用应该执行新的回调
		callCount := 0
		result, err := group.Do("forget_key", func() (any, error) {
			callCount++
			return "new_call", nil
		})

		if err != nil {
			t.Errorf("Forget后的调用应该成功，error = %v", err)
		}
		if result != "new_call" {
			t.Errorf("Forget后的调用 result = %v, want 'new_call'", result)
		}
		if callCount != 1 {
			t.Errorf("Forget后应该执行新的回调，callCount = %d", callCount)
		}
	})
}

// ========== CallGroup.Wait() 测试 ==========

// TestWait 测试 Wait 方法
func TestWait(t *testing.T) {
	group := &CallGroup{}

	t.Run("等待所有调用完成", func(t *testing.T) {
		// 启动多个慢调用
		for i := 0; i < 5; i++ {
			go func(idx int) {
				group.Do(fmt.Sprintf("wait_key_%d", idx), func() (any, error) {
					time.Sleep(50 * time.Millisecond)
					return idx, nil
				})
			}(i)
		}

		// 等待一小段时间确保调用已开始
		time.Sleep(10 * time.Millisecond)

		// Wait 应该阻塞直到所有调用完成
		group.Wait()

		// 现在大小应该为0
		if size := group.Size(); size != 0 {
			t.Errorf("Wait() 后 Size() = %v, want 0", size)
		}
	})

	t.Run("没有调用时立即返回", func(t *testing.T) {
		start := time.Now()
		group.Wait()
		elapsed := time.Since(start)

		if elapsed > 100*time.Millisecond {
			t.Errorf("Wait() 耗时 %v，应该立即返回", elapsed)
		}
	})
}

// ========== CallGroup.DoWithTimeout() 测试 ==========

// TestDoWithTimeout 测试 DoWithTimeout 方法
func TestDoWithTimeout(t *testing.T) {
	group := &CallGroup{}

	t.Run("正常完成", func(t *testing.T) {
		result, err := group.DoWithTimeout("timeout_normal", func() (any, error) {
			return "normal_result", nil
		}, 100*time.Millisecond)

		if err != nil {
			t.Errorf("DoWithTimeout() error = %v", err)
		}
		if result != "normal_result" {
			t.Errorf("DoWithTimeout() result = %v, want 'normal_result'", result)
		}
	})

	t.Run("超时", func(t *testing.T) {
		result, err := group.DoWithTimeout("timeout_slow", func() (any, error) {
			time.Sleep(200 * time.Millisecond)
			return "slow_result", nil
		}, 50*time.Millisecond)

		if err == nil {
			t.Error("应该返回超时错误")
		}
		if result != nil {
			t.Errorf("DoWithTimeout() result = %v, want nil", result)
		}
	})

	t.Run("零超时", func(t *testing.T) {
		result, err := group.DoWithTimeout("timeout_zero", func() (any, error) {
			time.Sleep(10 * time.Millisecond)
			return "result", nil
		}, 0)

		// 零超时应该立即返回错误
		if err == nil {
			t.Error("零超时应该返回错误")
		}
		if result != nil {
			t.Errorf("零超时 result = %v, want nil", result)
		}
	})

	t.Run("并发超时调用", func(t *testing.T) {
		callCount := 0
		var mu sync.Mutex
		var wg sync.WaitGroup

		for i := 0; i < 3; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := group.DoWithTimeout("timeout_concurrent", func() (any, error) {
					mu.Lock()
					callCount++
					mu.Unlock()
					time.Sleep(100 * time.Millisecond)
					return "result", nil
				}, 200*time.Millisecond)

				// 应该都成功
				if err != nil {
					t.Errorf("DoWithTimeout() error = %v", err)
				}
			}()
		}

		wg.Wait()

		if callCount != 1 {
			t.Errorf("即使超时，原调用仍会继续，应该只调用一次，实际调用 %d 次", callCount)
		}
	})
}

// ========== 集成测试 ==========

// TestIntegrationSingleFlight 测试完整的 singleFlight 场景
func TestIntegrationSingleFlight(t *testing.T) {
	group := &CallGroup{}

	t.Run("防止缓存击穿场景", func(t *testing.T) {
		cacheMissCount := 0
		var wg sync.WaitGroup

		// 模拟100个并发请求访问同一个key
		for i := 0; i < 100; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				result, err := group.Do("hot_key", func() (any, error) {
					// 模拟数据库查询
					cacheMissCount++
					time.Sleep(50 * time.Millisecond)
					return "data_from_db", nil
				})

				if err != nil {
					t.Errorf("请求 %d 失败: %v", id, err)
				}
				if result != "data_from_db" {
					t.Errorf("请求 %d 结果错误: %v", id, result)
				}
			}(i)
		}

		wg.Wait()

		// 验证只查询了一次数据库
		if cacheMissCount != 1 {
			t.Errorf("应该只查询一次数据库，实际查询 %d 次", cacheMissCount)
		}
	})

	t.Run("不同key分别执行", func(t *testing.T) {
		callCountMap := make(map[string]int)
		var mu sync.Mutex
		var wg sync.WaitGroup

		keys := []string{"user:1", "user:2", "user:3"}

		for _, key := range keys {
			wg.Add(1)
			go func(k string) {
				defer wg.Done()
				group.Do(k, func() (any, error) {
					mu.Lock()
					callCountMap[k]++
					mu.Unlock()
					return "user_data", nil
				})
			}(key)
		}

		wg.Wait()

		// 每个key都应该执行一次
		for _, key := range keys {
			if count := callCountMap[key]; count != 1 {
				t.Errorf("key %s 应该执行1次，实际执行 %d 次", key, count)
			}
		}
	})
}

// TestIntegrationErrorHandling 测试错误处理场景
func TestIntegrationErrorHandling(t *testing.T) {
	group := &CallGroup{}

	t.Run("错误共享", func(t *testing.T) {
		// 单飞只合并"同时进行中"的调用：阻塞首个执行者，确保其余调用先进入等待队列
		firstEntered := make(chan struct{})
		release := make(chan struct{})
		var once sync.Once
		callCount := 0
		var countMu sync.Mutex
		var wg sync.WaitGroup

		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				result, err := group.Do("error_key", func() (any, error) {
					countMu.Lock()
					callCount++
					countMu.Unlock()
					once.Do(func() { close(firstEntered) })
					<-release
					return nil, fmt.Errorf("db connection failed")
				})

				if err == nil {
					t.Error("应该返回错误")
				}
				if result != nil {
					t.Errorf("错误时 result 应该为 nil，got %v", result)
				}
			}()
		}

		<-firstEntered
		time.Sleep(50 * time.Millisecond) // 等待其余调用者进入等待队列
		close(release)
		wg.Wait()

		if callCount != 1 {
			t.Errorf("并发中的错误调用应该只执行一次，实际调用 %d 次", callCount)
		}
	})

	t.Run("重试场景", func(t *testing.T) {
		attempt := 0
		callback := func() (any, error) {
			attempt++
			if attempt == 1 {
				return nil, fmt.Errorf("first attempt failed")
			}
			return "success", nil
		}

		// 第一次失败
		_, err := group.Do("retry_key", callback)
		if err == nil {
			t.Error("第一次调用应该失败")
		}

		// 第二次重试成功（单飞不缓存已完成的结果，串行重试会重新执行回调）
		result, err := group.Do("retry_key", callback)

		if err != nil {
			t.Errorf("重试应该成功，error = %v", err)
		}
		if result != "success" {
			t.Errorf("重试结果 = %v, want 'success'", result)
		}
		if attempt != 2 {
			t.Errorf("应该尝试2次，实际尝试 %d 次", attempt)
		}
	})
}

// TestIntegrationTiming 测试时序相关场景
func TestIntegrationTiming(t *testing.T) {
	group := &CallGroup{}

	t.Run("快速连续调用", func(t *testing.T) {
		// 阻塞首个执行者，确保5个调用都处于 in-flight 状态后才真正执行
		// （单飞只合并进行中的调用，无缓存语义；瞬时回调下先后到达的调用会各自执行）
		firstEntered := make(chan struct{})
		release := make(chan struct{})
		var once sync.Once
		results := make([]any, 5)
		var wg sync.WaitGroup

		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				result, _ := group.Do("timing_key", func() (any, error) {
					once.Do(func() { close(firstEntered) })
					<-release
					return "shared_result", nil
				})
				results[idx] = result
			}(i)
		}

		<-firstEntered
		time.Sleep(50 * time.Millisecond) // 等待其余调用者进入等待队列
		close(release)
		wg.Wait()

		// 所有结果应该相同
		for i, result := range results {
			if result != "shared_result" {
				t.Errorf("results[%d] = %v, 应该共享结果 %v", i, result, "shared_result")
			}
		}
	})

	t.Run("长时间调用", func(t *testing.T) {
		start := time.Now()

		result, err := group.Do("long_key", func() (any, error) {
			time.Sleep(100 * time.Millisecond)
			return "long_result", nil
		})

		elapsed := time.Since(start)

		if err != nil {
			t.Errorf("长时间调用失败: %v", err)
		}
		if result != "long_result" {
			t.Errorf("长时间调用结果 = %v, want 'long_result'", result)
		}
		if elapsed < 100*time.Millisecond {
			t.Errorf("耗时应该至少100ms，实际 %v", elapsed)
		}
	})
}

// ========== 基准测试 ==========

// BenchmarkDo 性能测试 - Do方法
func BenchmarkDo(b *testing.B) {
	group := &CallGroup{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		group.Do("bench_key", func() (any, error) {
			return "result", nil
		})
	}
}

// BenchmarkDoConcurrent 并发Do性能测试
func BenchmarkDoConcurrent(b *testing.B) {
	group := &CallGroup{}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			group.Do("bench_concurrent", func() (any, error) {
				return "result", nil
			})
		}
	})
}

// BenchmarkDoChan 性能测试 - DoChan方法
func BenchmarkDoChan(b *testing.B) {
	group := &CallGroup{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ch := group.DoChan("bench_chan", func() (any, error) {
			return "result", nil
		})
		<-ch
	}
}

// BenchmarkSize 性能测试 - Size方法
func BenchmarkSize(b *testing.B) {
	group := &CallGroup{}

	// 启动一个持续调用
	go func() {
		for {
			group.Do("size_bench", func() (any, error) {
				time.Sleep(10 * time.Millisecond)
				return nil, nil
			})
		}
	}()

	time.Sleep(5 * time.Millisecond)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		group.Size()
	}
}

// BenchmarkKeys 性能测试 - Keys方法
func BenchmarkKeys(b *testing.B) {
	group := &CallGroup{}

	// 启动多个持续调用
	for i := 0; i < 5; i++ {
		go func(idx int) {
			group.Do(fmt.Sprintf("keys_bench_%d", idx), func() (any, error) {
				time.Sleep(10 * time.Millisecond)
				return nil, nil
			})
		}(i)
	}

	time.Sleep(5 * time.Millisecond)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		group.Keys()
	}
}

// BenchmarkCallOperations 性能测试 - Call操作
func BenchmarkCallOperations(b *testing.B) {
	call := &Call{
		startTime: time.Now().Add(-100 * time.Millisecond),
		endTime:   time.Now().Add(-50 * time.Millisecond),
		res:       "benchmark_result",
		err:       nil,
	}

	b.Run("Result", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			call.Result()
		}
	})

	b.Run("Duration", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			call.Duration()
		}
	})

	b.Run("Done", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			call.Done()
		}
	})
}
