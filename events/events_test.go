package events

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// TestEventBus_Subscribe 测试事件订阅
func TestEventBus_Subscribe(t *testing.T) {
	bus := NewEventBus()

	received := false
	var mu sync.Mutex

	bus.Subscribe("test.event", func(e Event) {
		mu.Lock()
		defer mu.Unlock()
		received = true
	})

	event := NewBaseEvent("test.event", "test")
	bus.Publish(event)

	// 给一点时间让事件处理完成
	time.Sleep(10 * time.Millisecond)

	mu.Lock()
	if !received {
		t.Error("事件未被接收")
	} else {
		t.Log("✓ 事件订阅和发布成功")
	}
	mu.Unlock()
}

// TestEventBus_MultipleSubscribers 测试多个订阅者
func TestEventBus_MultipleSubscribers(t *testing.T) {
	bus := NewEventBus()

	var count int
	var mu sync.Mutex

	// 3个订阅者
	for i := 0; i < 3; i++ {
		bus.Subscribe("test.event", func(e Event) {
			mu.Lock()
			count++
			mu.Unlock()
		})
	}

	event := NewBaseEvent("test.event", "test")
	bus.Publish(event)

	time.Sleep(10 * time.Millisecond)

	mu.Lock()
	if count != 3 {
		t.Errorf("应该有3个订阅者收到事件，实际: %d", count)
	} else {
		t.Logf("✓ 多个订阅者成功接收事件，数量: %d", count)
	}
	mu.Unlock()
}

// TestEventBus_EventFiltering 测试事件类型过滤
func TestEventBus_EventFiltering(t *testing.T) {
	bus := NewEventBus()

	type1Received := false
	type2Received := false

	bus.Subscribe("type1", func(e Event) {
		type1Received = true
	})

	bus.Subscribe("type2", func(e Event) {
		type2Received = true
	})

	// 只发布 type1 事件
	bus.Publish(NewBaseEvent("type1", "test"))
	time.Sleep(10 * time.Millisecond)

	if !type1Received {
		t.Error("type1 订阅者应该收到事件")
	}
	if type2Received {
		t.Error("type2 订阅者不应该收到 type1 事件")
	}

	t.Log("✓ 事件类型过滤正确")
}

// TestEventBus_AsyncSubscribe 测试异步订阅
func TestEventBus_AsyncSubscribe(t *testing.T) {
	bus := NewEventBus()

	received := make(chan bool, 1)

	bus.SubscribeAsync("test.event", func(e Event) {
		// 异步执行
		time.Sleep(50 * time.Millisecond)
		received <- true
	})

	start := time.Now()
	bus.Publish(NewBaseEvent("test.event", "test"))

	// PublishAsync 应该立即返回
	elapsed := time.Since(start)
	if elapsed > 10*time.Millisecond {
		t.Errorf("PublishAsync 应该立即返回，实际耗时: %v", elapsed)
	}

	// 等待异步处理完成
	select {
	case <-received:
		t.Log("✓ 异步订阅工作正常")
	case <-time.After(200 * time.Millisecond):
		t.Error("异步处理超时")
	}
}

// TestEventBus_PublishAsync 测试异步发布
func TestEventBus_PublishAsync(t *testing.T) {
	bus := NewEventBus()

	blockingHandler := make(chan struct{})

	bus.Subscribe("test.event", func(e Event) {
		<-blockingHandler // 阻塞处理器
	})

	start := time.Now()
	bus.PublishAsync(NewBaseEvent("test.event", "test"))

	// PublishAsync 应该立即返回
	elapsed := time.Since(start)
	if elapsed > 10*time.Millisecond {
		t.Errorf("PublishAsync 应该立即返回，实际耗时: %v", elapsed)
	}

	// 释放处理器
	close(blockingHandler)
	time.Sleep(50 * time.Millisecond)

	t.Log("✓ PublishAsync 工作正常")
}

// TestEventBus_Unsubscribe 测试取消订阅
func TestEventBus_Unsubscribe(t *testing.T) {
	bus := NewEventBus()

	received := false
	bus.Subscribe("test.event", func(e Event) {
		received = true
	})

	// 取消订阅
	bus.Unsubscribe("test.event")

	// 发布事件
	bus.Publish(NewBaseEvent("test.event", "test"))
	time.Sleep(10 * time.Millisecond)

	if received {
		t.Error("取消订阅后不应该收到事件")
	} else {
		t.Log("✓ 取消订阅成功")
	}
}

// TestEventBus_GetSubscriberCount 测试获取订阅者数量
func TestEventBus_GetSubscriberCount(t *testing.T) {
	bus := NewEventBus()

	count := bus.GetSubscriberCount("test.event")
	if count != 0 {
		t.Errorf("初始订阅者数量应该为0，实际: %d", count)
	}

	bus.Subscribe("test.event", func(e Event) {})
	bus.Subscribe("test.event", func(e Event) {})

	count = bus.GetSubscriberCount("test.event")
	if count != 2 {
		t.Errorf("订阅者数量应该为2，实际: %d", count)
	}

	t.Log("✓ 订阅者数量统计正确")
}

// TestEventBus_Clear 测试清空订阅者
func TestEventBus_Clear(t *testing.T) {
	bus := NewEventBus()

	bus.Subscribe("event1", func(e Event) {})
	bus.Subscribe("event2", func(e Event) {})

	bus.Clear()

	count1 := bus.GetSubscriberCount("event1")
	count2 := bus.GetSubscriberCount("event2")

	if count1 != 0 || count2 != 0 {
		t.Error("清空后订阅者数量应该为0")
	} else {
		t.Log("✓ 清空订阅者成功")
	}
}

// TestEventBus_PublishWithTimeout 测试带超时的发布
func TestEventBus_PublishWithTimeout(t *testing.T) {
	bus := NewEventBus()

	// 测试正常情况
	bus.Subscribe("test.fast", func(e Event) {
		// 快速处理
	})

	success := bus.PublishWithTimeout(NewBaseEvent("test.fast", "test"), 100*time.Millisecond)
	if !success {
		t.Error("快速处理应该成功")
	}

	// 测试超时情况
	blocker := make(chan struct{})
	bus.Subscribe("test.slow", func(e Event) {
		<-blocker // 阻塞
	})

	success = bus.PublishWithTimeout(NewBaseEvent("test.slow", "test"), 50*time.Millisecond)
	if success {
		t.Error("超时的处理应该返回false")
	}

	close(blocker)
	time.Sleep(50 * time.Millisecond)

	t.Log("✓ 带超时的发布工作正常")
}

// TestEventBus_Concurrency 测试并发安全性
func TestEventBus_Concurrency(t *testing.T) {
	bus := NewEventBus()

	var wg sync.WaitGroup
	var count int
	var mu sync.Mutex

	// 100个并发的订阅
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bus.Subscribe("test.event", func(e Event) {
				mu.Lock()
				count++
				mu.Unlock()
			})
		}()
	}

	// 100个并发发布
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bus.Publish(NewBaseEvent("test.event", "test"))
		}()
	}

	wg.Wait()
	time.Sleep(100 * time.Millisecond)

	t.Logf("✓ 并发测试通过，订阅者收到事件: %d 次", count)
}

// TestBaseEvent 测试基础事件
func TestBaseEvent(t *testing.T) {
	event := NewBaseEvent("test.type", "test.source")

	if event.Type() != "test.type" {
		t.Errorf("事件类型错误，期望: test.type, 实际: %s", event.Type())
	}

	if event.Source() != "test.source" {
		t.Errorf("事件源错误，期望: test.source, 实际: %s", event.Source())
	}

	if time.Since(event.Timestamp()) > time.Second {
		t.Error("事件时间戳应该接近当前时间")
	}

	t.Log("✓ BaseEvent 工作正常")
}

// TestDataFetchedEvent 测试数据获取完成事件
func TestDataFetchedEvent(t *testing.T) {
	event := NewDataFetchedEvent("BTCUSDT", "1d", "binance", []int{1, 2, 3}, 3, 100*time.Millisecond)

	if event.Symbol != "BTCUSDT" {
		t.Errorf("Symbol 错误，期望: BTCUSDT, 实际: %s", event.Symbol)
	}

	if event.Type() != EventTypeDataFetched {
		t.Errorf("事件类型错误，期望: %s, 实际: %s", EventTypeDataFetched, event.Type())
	}

	t.Log("✓ DataFetchedEvent 工作正常")
}

// TestErrorOccurredEvent 测试错误发生事件
func TestErrorOccurredEvent(t *testing.T) {
	testErr := errors.New("测试错误")
	event := NewErrorOccurredEvent(testErr, "测试上下文", "high", "test_component")

	if event.Error != testErr {
		t.Error("错误信息不匹配")
	}

	if event.Severity != "high" {
		t.Errorf("严重程度错误，期望: high, 实际: %s", event.Severity)
	}

	if event.Component != "test_component" {
		t.Errorf("组件名称错误，期望: test_component, 实际: %s", event.Component)
	}

	t.Log("✓ ErrorOccurredEvent 工作正常")
}

// TestSignalGeneratedEvent 测试信号生成事件
func TestSignalGeneratedEvent(t *testing.T) {
	signal := map[string]any{"type": "MACD"}
	event := NewSignalGeneratedEvent(signal, "BTCUSDT", "1d", "MACD", "上涨", 0.85)

	if event.SignalType != "MACD" {
		t.Errorf("信号类型错误，期望: MACD, 实际: %s", event.SignalType)
	}

	if event.Direction != "上涨" {
		t.Errorf("方向错误，期望: 上涨, 实际: %s", event.Direction)
	}

	if event.Confidence != 0.85 {
		t.Errorf("置信度错误，期望: 0.85, 实际: %f", event.Confidence)
	}

	t.Log("✓ SignalGeneratedEvent 工作正常")
}

// BenchmarkEventBus_Publish 性能测试
func BenchmarkEventBus_Publish(b *testing.B) {
	bus := NewEventBus()

	for i := 0; i < 100; i++ {
		bus.Subscribe("test.event", func(e Event) {})
	}

	event := NewBaseEvent("test.event", "test")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Publish(event)
	}
}

// BenchmarkEventBus_PublishAsync 性能测试
func BenchmarkEventBus_PublishAsync(b *testing.B) {
	bus := NewEventBus()

	for i := 0; i < 100; i++ {
		bus.Subscribe("test.event", func(e Event) {})
	}

	event := NewBaseEvent("test.event", "test")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.PublishAsync(event)
	}
}
