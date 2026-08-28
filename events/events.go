package events

import (
	"reflect"
	"sync"
	"time"

	eventBus "github.com/asaskevich/EventBus"
)

// Event 事件接口
type Event interface {
	// Timestamp 获取事件发生时间
	Timestamp() time.Time

	// Type 获取事件类型标识符
	Type() string

	// Source 获取事件源（可选，用于追踪事件来源）
	Source() string
}

// EventHandler 事件处理器函数类型
type EventHandler func(Event)

// EventBus 事件总线
// 实现发布-订阅模式，支持类型订阅、异步处理、并发安全
// subscriber 记录单个订阅者：原始处理器与底层包装器的对应关系
// 注销底层订阅时必须传入注册时的同一个 wrapper 实例（底层按函数值匹配）
type subscriber struct {
	handler EventHandler
	wrapper func(...any)
}

type EventBus struct {
	bus           eventBus.Bus            // 底层事件总线
	subscriberMap map[string][]subscriber // 事件类型 -> 订阅者列表
	mutex         sync.RWMutex            // 读写锁
}

// NewEventBus 创建新的事件总线
func NewEventBus() *EventBus {
	return &EventBus{
		bus:           eventBus.New(),
		subscriberMap: make(map[string][]subscriber),
	}
}

// newWrapper 创建底层事件总线的适配器，将 any 参数适配为 Event 接口
func newWrapper(handler EventHandler) func(...any) {
	return func(args ...any) {
		if len(args) > 0 {
			if event, ok := args[0].(Event); ok {
				handler(event)
			}
		}
	}
}

// Subscribe 订阅事件
func (eb *EventBus) Subscribe(eventType string, handler EventHandler) {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	wrapper := newWrapper(handler)

	// 保存 handler 与 wrapper 的对应关系，用于后续注销
	eb.subscriberMap[eventType] = append(eb.subscriberMap[eventType], subscriber{
		handler: handler,
		wrapper: wrapper,
	})

	// 订阅底层事件总线
	eb.bus.Subscribe(eventType, wrapper)
}

// SubscribeAsync 异步订阅事件
func (eb *EventBus) SubscribeAsync(eventType string, handler EventHandler) {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	wrapper := newWrapper(handler)

	// 保存 handler 与 wrapper 的对应关系，用于后续注销
	eb.subscriberMap[eventType] = append(eb.subscriberMap[eventType], subscriber{
		handler: handler,
		wrapper: wrapper,
	})

	// 订阅底层事件总线（异步，非事务性）
	eb.bus.SubscribeAsync(eventType, wrapper, false)
}

// Unsubscribe 取消订阅
func (eb *EventBus) Unsubscribe(eventType string) {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	// 用注册时的同一 wrapper 实例注销底层订阅
	if subscribers, exists := eb.subscriberMap[eventType]; exists {
		for _, s := range subscribers {
			eb.bus.Unsubscribe(eventType, s.wrapper)
		}
		delete(eb.subscriberMap, eventType)
	}
}

// Publish 发布事件
func (eb *EventBus) Publish(event Event) {
	eb.bus.Publish(event.Type(), event)
}

// PublishAsync 异步发布事件
// 在独立 goroutine 中执行发布流程，立即返回，不阻塞调用方
// 注意：即使订阅者通过 Subscribe 同步注册，其处理器也在后台 goroutine 中执行
func (eb *EventBus) PublishAsync(event Event) {
	go eb.bus.Publish(event.Type(), event)
}

// PublishWithTimeout 带超时的发布事件
func (eb *EventBus) PublishWithTimeout(event Event, timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		eb.bus.Publish(event.Type(), event)
		// 等待异步处理器完成
		eb.bus.(eventBus.BusController).WaitAsync()
		close(done)
	}()

	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

// GetSubscriberCount 获取指定事件类型的订阅者数量
func (eb *EventBus) GetSubscriberCount(eventType string) int {
	eb.mutex.RLock()
	defer eb.mutex.RUnlock()
	return len(eb.subscriberMap[eventType])
}

// Clear 清空所有订阅者
func (eb *EventBus) Clear() {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	// 清空订阅者映射
	eb.subscriberMap = make(map[string][]subscriber)
}

// HasCallback 检查是否有订阅者
func (eb *EventBus) HasCallback(eventType string) bool {
	return eb.bus.(eventBus.BusController).HasCallback(eventType)
}

// WaitAsync 等待所有异步处理器完成
func (eb *EventBus) WaitAsync() {
	eb.bus.(eventBus.BusController).WaitAsync()
}

// UnsubscribeHandler 取消特定处理器
func (eb *EventBus) UnsubscribeHandler(eventType string, handler EventHandler) {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	if subscribers, exists := eb.subscriberMap[eventType]; exists {
		// 通过比较函数指针找到对应的订阅者
		targetPtr := reflect.ValueOf(handler).Pointer()
		for i, s := range subscribers {
			if reflect.ValueOf(s.handler).Pointer() == targetPtr {
				// 用注册时的同一 wrapper 实例注销底层订阅
				eb.bus.Unsubscribe(eventType, s.wrapper)

				// 从列表中移除
				eb.subscriberMap[eventType] = append(subscribers[:i], subscribers[i+1:]...)
				break
			}
		}
	}
}

// ==================== 预定义事件类型 ====================

// 事件类型常量
const (
	EventTypeDataFetched      = "data.fetched"      // 数据获取完成
	EventTypeDataFetchFailed  = "data.fetch_failed" // 数据获取失败
	EventTypeAnalysisStarted  = "analysis.started"  // 分析开始
	EventTypeAnalysisComplete = "analysis.complete" // 分析完成
	EventTypeSignalGenerated  = "signal.generated"  // 信号生成
	EventTypeSignalSent       = "signal.sent"       // 信号已发送
	EventTypeErrorOccurred    = "error.occurred"    // 错误发生
	EventTypeHealthCheck      = "health.check"      // 健康检查
)

// ==================== 具体事件实现 ====================

// BaseEvent 基础事件
//
// 提供事件的通用实现，其他事件可以嵌入此结构体。
type BaseEvent struct {
	timestamp time.Time
	eventType string
	source    string
}

// Timestamp 获取事件时间
func (be *BaseEvent) Timestamp() time.Time {
	return be.timestamp
}

// Type 获取事件类型
func (be *BaseEvent) Type() string {
	return be.eventType
}

// Source 获取事件源
func (be *BaseEvent) Source() string {
	return be.source
}

// NewBaseEvent 创建基础事件
func NewBaseEvent(eventType, source string) *BaseEvent {
	return &BaseEvent{
		timestamp: time.Now(),
		eventType: eventType,
		source:    source,
	}
}

// DataFetchedEvent 数据获取完成事件
//
// 当数据源成功获取K线数据时发布此事件。
type DataFetchedEvent struct {
	*BaseEvent
	Symbol   string // 交易对符号
	Interval string // K线周期
	// Source 从 BaseEvent.Source() 方法获取
	Data     any           // 获取的数据（可以是 []candle.Candle 或其他类型）
	Count    int           // 数据数量
	Duration time.Duration // 获取耗时
}

// NewDataFetchedEvent 创建数据获取完成事件
func NewDataFetchedEvent(symbol, interval, source string, data any, count int, duration time.Duration) *DataFetchedEvent {
	return &DataFetchedEvent{
		BaseEvent: NewBaseEvent(EventTypeDataFetched, source),
		Symbol:    symbol,
		Interval:  interval,
		Data:      data,
		Count:     count,
		Duration:  duration,
	}
}

// DataFetchFailedEvent 数据获取失败事件
//
// 当数据源获取数据失败时发布此事件。
type DataFetchFailedEvent struct {
	*BaseEvent
	Symbol   string // 交易对符号
	Interval string // K线周期
	// Source 从 BaseEvent.Source() 方法获取
	Error error // 错误信息
	Retry int   // 重试次数
}

// NewDataFetchFailedEvent 创建数据获取失败事件
func NewDataFetchFailedEvent(symbol, interval, source string, err error, retry int) *DataFetchFailedEvent {
	return &DataFetchFailedEvent{
		BaseEvent: NewBaseEvent(EventTypeDataFetchFailed, source),
		Symbol:    symbol,
		Interval:  interval,
		Error:     err,
		Retry:     retry,
	}
}

// AnalysisStartedEvent 分析开始事件
//
// 当技术分析开始时发布此事件。
type AnalysisStartedEvent struct {
	*BaseEvent
	Symbol     string   // 交易对符号
	Interval   string   // K线周期
	Indicators []string // 要分析的指标列表
}

// NewAnalysisStartedEvent 创建分析开始事件
func NewAnalysisStartedEvent(symbol, interval string, indicators []string) *AnalysisStartedEvent {
	return &AnalysisStartedEvent{
		BaseEvent:  NewBaseEvent(EventTypeAnalysisStarted, "analysis"),
		Symbol:     symbol,
		Interval:   interval,
		Indicators: indicators,
	}
}

// AnalysisCompleteEvent 分析完成事件
//
// 当技术分析完成时发布此事件。
type AnalysisCompleteEvent struct {
	*BaseEvent
	Symbol   string         // 交易对符号
	Interval string         // K线周期
	Result   any            // 分析结果
	Duration time.Duration  // 分析耗时
	Metadata map[string]any // 额外元数据
}

// NewAnalysisCompleteEvent 创建分析完成事件
func NewAnalysisCompleteEvent(symbol, interval string, result any, duration time.Duration) *AnalysisCompleteEvent {
	return &AnalysisCompleteEvent{
		BaseEvent: NewBaseEvent(EventTypeAnalysisComplete, "analysis"),
		Symbol:    symbol,
		Interval:  interval,
		Result:    result,
		Duration:  duration,
		Metadata:  make(map[string]any),
	}
}

// SignalGeneratedEvent 信号生成事件
//
// 当交易信号生成时发布此事件。
type SignalGeneratedEvent struct {
	*BaseEvent
	Signal     any            // 信号对象
	Symbol     string         // 交易对符号
	Interval   string         // K线周期
	SignalType string         // 信号类型（MACD, KDJ等）
	Direction  string         // 方向（上涨/下跌）
	Confidence float64        // 信号置信度
	Metadata   map[string]any // 额外元数据
}

// NewSignalGeneratedEvent 创建信号生成事件
func NewSignalGeneratedEvent(signal any, symbol, interval, signalType, direction string, confidence float64) *SignalGeneratedEvent {
	return &SignalGeneratedEvent{
		BaseEvent:  NewBaseEvent(EventTypeSignalGenerated, "analysis"),
		Signal:     signal,
		Symbol:     symbol,
		Interval:   interval,
		SignalType: signalType,
		Direction:  direction,
		Confidence: confidence,
		Metadata:   make(map[string]any),
	}
}

// SignalSentEvent 信号已发送事件
//
// 当信号通知发送完成时发布此事件。
type SignalSentEvent struct {
	*BaseEvent
	SignalID   string        // 信号ID
	Method     string        // 发送方式（email, dingding等）
	Recipients []string      // 接收者列表
	Success    bool          // 是否发送成功
	Error      error         // 错误信息（如果失败）
	Duration   time.Duration // 发送耗时
}

// NewSignalSentEvent 创建信号已发送事件
func NewSignalSentEvent(signalID, method string, recipients []string, success bool, err error, duration time.Duration) *SignalSentEvent {
	return &SignalSentEvent{
		BaseEvent:  NewBaseEvent(EventTypeSignalSent, "notification"),
		SignalID:   signalID,
		Method:     method,
		Recipients: recipients,
		Success:    success,
		Error:      err,
		Duration:   duration,
	}
}

// ErrorOccurredEvent 错误发生事件
//
// 当系统中发生错误时发布此事件。
type ErrorOccurredEvent struct {
	*BaseEvent
	Error     error          // 错误信息
	Context   string         // 错误上下文
	Severity  string         // 严重程度（low, medium, high, critical）
	Component string         // 发生错误的组件
	Metadata  map[string]any // 额外元数据
}

// NewErrorOccurredEvent 创建错误发生事件
func NewErrorOccurredEvent(err error, context, severity, component string) *ErrorOccurredEvent {
	return &ErrorOccurredEvent{
		BaseEvent: NewBaseEvent(EventTypeErrorOccurred, component),
		Error:     err,
		Context:   context,
		Severity:  severity,
		Component: component,
		Metadata:  make(map[string]any),
	}
}

// HealthCheckEvent 健康检查事件
//
// 当执行健康检查时发布此事件。
type HealthCheckEvent struct {
	*BaseEvent
	CheckName string         // 检查项名称
	Status    string         // 状态（healthy, unhealthy）
	Message   string         // 状态消息
	Duration  time.Duration  // 检查耗时
	Metadata  map[string]any // 额外元数据
}

// NewHealthCheckEvent 创建健康检查事件
func NewHealthCheckEvent(checkName, status, message string, duration time.Duration) *HealthCheckEvent {
	return &HealthCheckEvent{
		BaseEvent: NewBaseEvent(EventTypeHealthCheck, "health"),
		CheckName: checkName,
		Status:    status,
		Message:   message,
		Duration:  duration,
		Metadata:  make(map[string]any),
	}
}
