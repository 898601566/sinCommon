# CLAUDE.md

此文件提供 Claude Code (claude.ai/code) 在处理 `sinCommon` 模块代码时的指导。

## 项目概述

`sinCommon` 是 Sin 框架的**通用工具库**，提供各模块通用的工具函数和基础组件。这是一个经过生产环境验证的高质量 Go 工具库，专注于性能、易用性和可复用性。

**模块发布信息**：模块路径为 `github.com/898601566/sinCommon`（仓库：https://github.com/898601566/sinCommon ），外部项目通过 `go get github.com/898601566/sinCommon` 引入。源码中所有内部导入必须使用完整模块路径（如 `github.com/898601566/sinCommon/log`）。注意 `http`、`byte`、`time` 与标准库重名的包已加 `sin` 前缀（`sinhttp`、`sinbyte`、`sintime`），无需别名导入。

### 核心特性

- **模块化设计**: 代码按功能组织为平级子包（`log`、`str`、`dedup` 等），无额外目录层级
- **高性能**: 基于Uber Zap的日志系统、HTTP连接池、零字节拷贝
- **中文友好**: 字符串组件完整支持中文处理
- **生产就绪**: 所有组件都经过实际项目验证

## 目录结构

```
sinCommon/
├── sinbyte/               # 字节数组处理、类型转换
├── crypto/                # 哈希、AES加密
├── sinhttp/               # HTTP客户端、连接池
├── log/                   # 高性能日志系统（基于Zap）
├── num/                   # 数字处理、价格格式化
├── slice/                 # 泛型切片操作
├── str/                   # 字符串处理（中文支持）
├── sintime/               # 时间格式化、计算
├── util/                  # 通用工具函数
│
├── async/                 # 异步任务管理器
├── dedup/                 # 周期性去重管理器
├── events/                # 事件总线（发布-订阅）
├── output/                # 通知输出（钉钉、邮件等）
├── singleflight/          # 单飞模式（防缓存击穿）
│
└── README.md              # 项目说明
```

## Go 版本要求

- **Go 版本**: Go 1.24.6
- `slice` 使用泛型，需要 Go 1.18+
- 其他组件兼容 Go 1.13+

## 常用命令

### 构建
```bash
cd sinCommon
go build ./...
```

### 测试
```bash
# 运行所有测试
go test -v ./...

# 运行特定包的测试
go test -v ./sinbyte/...
go test -v ./async/...

# 查看测试覆盖率
go test -cover ./...
```

### 依赖管理
```bash
go mod tidy
go mod verify
```

## 模块架构

### 子包职责

| 子包 | 职责 | 主要功能 |
|------|------|----------|
| `sinbyte` | 字节操作 | 类型转换、编码解码、分割拼接 |
| `crypto` | 加密哈希 | MD5/SHA系列、AES加密 |
| `sinhttp` | HTTP客户端 | GET/POST、连接池、代理 |
| `log` | 日志系统 | Zap封装、按小时轮转、彩色输出 |
| `num` | 数字处理 | 精度控制、价格格式化、百分比 |
| `slice` | 切片操作 | 泛型增删改查、过滤转换 |
| `str` | 字符串处理 | 中文支持、命名转换、路径处理 |
| `sintime` | 时间处理 | 格式化、计算、周期处理 |
| `util` | 工具函数 | 类型判断、空值检查、API封装 |

### 独立模块

| 模块 | 职责 | 特点 |
|------|------|------|
| `async/` | 异步任务管理 | Goroutine池、信号量限流、优雅关闭 |
| `dedup/` | 周期性去重 | 三级存储（Redis/文件/内存）、可配置周期 |
| `events/` | 事件总线 | 发布-订阅、异步处理、并发安全 |
| `output/` | 通知输出 | 钉钉、邮件、IYUU、Server酱 |
| `singleFlight/` | 单飞模式 | 防缓存击穿、同步/异步/超时调用 |

## 重要概念

### 日志系统

**基于 Uber Zap 的高性能日志**，支持按小时轮转和多路径管理。

```go
import "github.com/898601566/sinCommon/log"

// 使用默认日志
log.InfoLog("启动服务")
log.ErrorLogf("错误: %v", err)

// 创建自定义路径日志
logger := log.NewSinLog("myApp/module")
logger.InfoLog("模块日志")

// 设置日志目录
log.SetLogDir("./logs")

// 异常恢复和调用栈追踪
defer func() {
    if r := recover(); r != nil {
        log.RecoverTrace(r)
    }
}()
```

**日志级别**：Debug、Info、Warn、Error、Panic

**输出方式**：
- 控制台：彩色输出（开发环境）
- 文件：按小时轮转（生产环境）

### 异步任务管理器

**Goroutine 池管理**，防止 goroutine 泄漏，支持并发限制和优雅关闭。

```go
import "github.com/898601566/sinCommon/async"

// 创建管理器（最大 10 个并发）
am := async.NewAsyncManager(10)
defer am.Shutdown(30 * time.Second)

// 异步执行任务
am.Go(func() {
    // 任务逻辑
})

// 等待所有任务完成
am.Wait()

// 获取统计信息
stats := am.GetStats()
```

### 周期性去重管理器

**三级存储策略**：Redis → 文件 → 内存，支持可配置周期（1/2/3/4/6/8/12/24小时）。

```go
import "github.com/898601566/sinCommon/dedup"

// 创建配置
cfg := dedup.DefaultConfig()
cfg.PeriodHours = 4

// 创建管理器
dm, _ := dedup.NewDedupManager(cfg)

// 检查内容是否已处理
if dm.IsContentOnce("signal:BTC:1d:up") {
    // 首次出现，发送通知
}
```

### 事件总线

**发布-订阅模式**的事件系统，支持异步处理和并发安全。

```go
import "github.com/898601566/sinCommon/events"

// 创建事件总线
bus := events.NewEventBus()

// 订阅事件
bus.Subscribe("data.fetched", func(e events.Event) {
    // 处理事件
})

// 发布事件
bus.Publish(&events.DataFetchedEvent{...})
```

## 并发安全改进 (v3.0)

### log 并发安全优化

**日志系统已完成并发安全改造**，重点改进：

1. **pathMapLog 并发保护**（logger.go:73-76）
   - 使用 `sync.RWMutex` 保护日志实例映射
   - 双重检查锁定模式，优化读多写少场景
   - 避免创建重复日志实例

2. **afterInfo 回调并发安全**（logger.go:119, 189-192）
   - 使用独立的 `sync.RWMutex` 保护回调函数
   - 避免回调函数更新时的竞态条件

3. **printfMutex 防止死锁**（logger.go:77）
   - 独立的互斥锁保护 Printf/Print
   - 避免与主日志锁产生死锁

4. **原子操作保护 lastCleanupDate**（logger.go:78, 814-826）
   - 使用 `atomic.Value` 代替直接读写
   - 确保清理日期检查的并发安全

### dedup/config 并发安全设计

**配置管理采用值语义**：
- 配置结构体通过值传递，避免共享状态
- `Validate()` 方法返回错误而非原地修改
- 配置创建后不可变，天然并发安全

### 并发安全最佳实践

| 场景 | 推荐方案 | 示例 |
|------|----------|------|
| 读多写少的映射 | `sync.RWMutex` | `pathMapLog` |
| 简单的状态标记 | `atomic.Value` | `lastCleanupDate` |
| 配置对象 | 值传递（不可变） | `dedup.Config` |
| 复杂的共享状态 | `sync.Mutex` | `mutex`, `printfMutex` |
| 计数器/标志位 | `atomic.Int64` / `atomic.Bool` | - |

## 开发注意事项

### 添加新功能

1. **选择合适的位置**：
   - 通用工具 → `util/`
   - 数据处理 → `byte/`, `str/`, `num/`
   - 独立功能 → 新建顶级目录（如 `async/`）

2. **遵循现有模式**：
   - 使用泛型实现类型安全
   - 添加充分的单元测试
   - 编写中文注释和文档

3. **更新文档**：
   - 更新 `README.md`
   - 更新 `CLAUDE.md`

### 代码风格

- **命名约定**：驼峰命名，缩写词大写（`HTTP`、`URL`）
- **注释规范**：使用中文注释，说明用途和参数
- **错误处理**：始终处理错误，使用 `fmt.Errorf` 包装
- **并发安全**：使用 `sync.RWMutex` 保护共享状态

## 代码注释规范

### 注释模板

```go
// 结构体注释：简要说明 + 关键设计
// AsyncManager 异步任务管理器
// 使用信号量限制并发数，防止 goroutine 泄漏
type AsyncManager struct {
    ctx            context.Context
    cancel         context.CancelFunc
    sem            chan struct{} // 信号量，限制并发数
    maxGoroutineNum  int
    ...
}

// 函数注释：功能说明 + 业务流程（如果复杂）
// Go 异步执行任务
// 流程：获取信号量 -> 执行任务 -> 释放信号量
func (am *AsyncManager) Go(fn func()) { ... }

// NewSinLog 创建新的日志实例
// 如果路径已存在实例，直接返回缓存的实例
func NewSinLog(path string) *SinLog { ... }
```

### 注释原则

1. **精简冗余注释**：移除显而易见的参数说明、冗余的示例代码
2. **补齐业务流程**：为核心业务流程添加清晰的步骤说明
3. **保持关键注释**：保留复杂算法和关键逻辑的注释
4. **使用分段注释**：用 `// ====================` 分隔代码区域

### 示例对比

```go
// ❌ 冗余注释
// NewAsyncManager 创建异步任务管理器
//
// 参数：
//
//	maxGoroutineNum: 最大并发 goroutine 数量
//
// 返回：
//
//	*AsyncManager: 新的异步管理器实例
func NewAsyncManager(maxGoroutineNum int) *AsyncManager { ... }

// ✅ 精简注释
// NewAsyncManager 创建异步任务管理器
func NewAsyncManager(maxGoroutineNum int) *AsyncManager { ... }
```

### 分段注释规范

```go
// ==================== 核心方法 ====================

// Do 执行回调函数
// ...

// ==================== 辅助类型和方法 ====================

// Result 表示 DoChan 的返回结果
// ...

// ==================== 全局公开函数 ====================

// Print 输出信息到控制台
// ...
```

### 性能考虑

- **HTTP请求**：使用连接池 `http/pool.go`
- **日志**：Zap 是零分配的高性能日志
- **字节操作**：使用预分配容量，避免多次内存分配
- **切片操作**：使用泛型避免类型断言开销

## 测试策略

### 单元测试

每个子包都应有充分的单元测试：

```go
func TestMd5Encode(t *testing.T) {
    result := Md5Encode("hello")
    expected := "5d41402abc4b2a76b9719d911017c592"
    if result != expected {
        t.Errorf("expected %s, got %s", expected, result)
    }
}
```

### 表驱动测试

用于测试多种输入场景：

```go
func TestRoundFloat(t *testing.T) {
    tests := []struct {
        value    float64
        precision int
        expected float64
    }{
        {3.14159, 2, 3.14},
        {2.71828, 3, 2.718},
    }
    for _, tt := range tests {
        if got := RoundFloat(tt.value, tt.precision); got != tt.expected {
            t.Errorf("RoundFloat(%v, %v) = %v; want %v",
                tt.value, tt.precision, got, tt.expected)
        }
    }
}
```

### 基准测试

用于性能测试：

```go
func BenchmarkMd5Encode(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Md5Encode("hello")
    }
}
```

## 依赖管理

### 主要依赖

| 依赖包 | 版本 | 用途 |
|-------|------|------|
| `go.uber.org/zap` | v1.21.0 | 高性能日志 |
| `github.com/spf13/viper` | v1.19.0 | 配置管理 |
| `github.com/jordan-wright/email` | v4.0.1 | 邮件发送 |
| `github.com/asaskevich/EventBus` | - | 事件总线 |
| `github.com/sourcegraph/conc` | v0.3.0 | 并发工具 |

### 添加新依赖

```bash
go get github.com/new/package@latest
go mod tidy
```

## 常见问题排查

### 编译错误

- **Go版本不足**：确保使用 Go 1.21+
- **依赖缺失**：运行 `go mod tidy`
- **路径错误**：使用 `replace` 指令时确保路径正确

### 日志问题

- **日志目录权限**：确保有写入权限
- **磁盘空间**：按小时轮转，注意磁盘空间
- **日志级别**：生产环境建议使用 Info 或更高级别

### 性能问题

- **HTTP超时**：设置合理的超时时间
- **Goroutine泄漏**：使用 `async.AsyncManager` 管理
- **内存占用**：日志文件会自动清理，检查配置

## 相关资源

- [README.md](./README.md) - 项目说明和使用指南
