# Common - 通用工具库

Common 是 Sin 框架的基础工具库，提供各模块通用的工具函数和基础组件。

## 功能特性

- ✅ **日志系统**: 基于 Uber Zap 的高性能日志，支持按小时轮转、彩色输出、多路径管理
- ✅ **加密工具**: MD5/SHA1/SHA256/SHA512 哈希算法，AES 128位 CBC模式加密解密
- ✅ **HTTP 客户端**: 简洁的 HTTP 请求封装
- ✅ **字符串处理**: 路径处理、分割拼接、长度截取（支持中文）、大小写转换、清理替换
- ✅ **字节操作**: 字节转换、编码解码、分割拼接、填充修剪
- ✅ **数字处理**: 数字转换、格式化、精度控制、中文数字
- ✅ **切片操作**: 切片的增删改查、统计、转换
- ✅ **单飞模式**: 防止缓存击穿的并发控制，支持同步/异步/超时调用
- ✅ **异步任务管理**: Goroutine 池，防止 goroutine 泄漏，支持并发限制和优雅关闭
- ✅ **周期性去重**: 支持可配置周期的去重管理，三级存储策略（Redis/文件/内存）
- ✅ **事件总线**: 发布-订阅模式的事件系统，支持异步处理和并发安全
- ✅ **工具函数**: 类型判断、空值检查、API 响应封装

## 安装

```bash
go mod tidy
```

## 依赖

```go
require (
    github.com/spf13/viper v1.19.0
    go.uber.org/zap v1.21.0
    github.com/jordan-wright/email v4.0.1
)
```

## 并发安全说明 (v3.0)

本项目已完成并发安全改造，确保所有公共 API 在并发场景下的安全性。

### 并发安全改进要点

**日志系统 (pkg/log)**
- ✅ 日志实例映射使用读写锁保护
- ✅ 回调函数更新使用独立锁保护
- ✅ 清理日期使用原子操作
- ✅ 防止死锁的锁分离设计

**配置管理 (dedup/config)**
- ✅ 配置结构体采用值语义
- ✅ 不可变配置对象，天然并发安全

### 并发安全使用指南

```go
// ✓ 安全：多个 goroutine 可以同时使用日志
go func() {
    common.InfoLog("goroutine 1")
}()

go func() {
    common.InfoLog("goroutine 2")
}()

// ✓ 安全：每个 goroutine 创建独立的日志实例
for i := 0; i < 10; i++ {
    go func(id int) {
        logger := common.NewSinLog(fmt.Sprintf("worker/%d", id))
        logger.InfoLog("working")
    }(i)
}

// ✓ 安全：配置对象通过值传递
cfg := common.DefaultDedupConfig()
cfg.PeriodHours = 4
dm, _ := common.NewDedupManager(cfg)
```

## 使用指南

### 日志系统

```go
import "sin/common"

// 使用默认日志实例
common.InfoLog("这是一条信息日志")
common.ErrorLogf("错误: %s", err)
common.Print("输出到控制台")

// 创建自定义路径的日志实例
logger := common.NewSinLog("myapp/module")
logger.InfoLog("模块日志")
logger.SetAfterInfo(func(format string, v ...any) {
    // 自定义日志输出后的处理
})

// 设置日志目录
common.SetLogDir("./logs")

// 异常恢复和调用栈追踪
defer func() {
    if r := recover(); r != nil {
        common.RecoverTrace(r)
    }
}()
```

### 加密工具

```go
import "sin/common"

// MD5 哈希
hash := common.Md5Encode("password")
hashBytes := common.Md5Bytes([]byte("password"))

// SHA 哈希系列
sha1 := common.Sha1Encode("data")
sha256 := common.Sha256Encode("data")
sha512 := common.Sha512Encode("data")

// 文件哈希
hash, err := common.Md5File("/path/to/file")
hash, err = common.Sha256File("/path/to/file")

// AES 128位 CBC模式加密解密
key := []byte("1234567890123456") // 16字节密钥
iv := []byte("1234567890123456")  // 16字节初始化向量

encrypted, err := common.AES128CBCEncrypt([]byte("plaintext"), key, iv)
decrypted, err := common.AES128CBCDecrypt(encrypted, key, iv)

// 十六进制编码
hexStr := common.BytesToHex([]byte{0x01, 0x02})
data, err := common.HexToBytes("0102")
```

### HTTP 客户端

```go
import "sin/common"

// 发送 GET 请求
resp, err := common.CurlGet("http://example.com/api")

// 发送 POST 请求
resp, err := common.CurlPost("http://example.com/api", jsonData)

// 发送 PUT 请求
resp, err := common.CurlPut("http://example.com/api", jsonData)

// 发送 DELETE 请求
resp, err := common.CurlDelete("http://example.com/api")

// 自定义请求
req := &CommonRequest{
    Url:    "http://example.com/api",
    Method: "GET",
    Header: map[string]string{"Authorization": "Bearer token"},
}
resp, err := CommonCurl(req)
```

### 字符串处理

```go
import "sin/common"

// 路径和URL处理
parts := common.PathToList("/api/v1/users")
path := common.ExtractPath("http://example.com/api/users")
port := common.GetPort("example.com:8080")

// 字符串分割和拼接
placeholders := common.GetPlaceholder(3, ",") // "?,?,?"
first := common.GetSplitFirst("a:b:c", ":")  // "a"
last := common.GetSplitLast("a:b:c", ":")    // "c"
result := common.Connect("a", "b", "c")       // "abc"

// 字符串长度和截取（支持中文）
length := common.GetStringLength("你好世界") // 4
first3 := common.FirstNChars("你好世界", 2)  // "你好"
last2 := common.LastNChars("你好世界", 2)    // "世界"
substr := common.Substr("你好世界", 1, 2)    // "好世"

// 字符串判断
isBlank := common.IsBlank("  ")   // true
notBlank := common.IsNotBlank("a") // true
anyBlank := common.IsAnyBlank("", "a", " ") // true
isEmpty := common.IsEmpty("")      // true

// 大小写转换（支持中文）
upper := common.ToUpperCase("hello")       // "HELLO"
lower := common.ToLowerCase("HELLO")       // "hello"
swap := common.SwapCase("HelloWorld")      // "hELLOwORLD"
camel := common.ToCamelCase("hello_world") // "HelloWorld"
snake := common.ToSnakeCase("HelloWorld")  // "hello_world"
kebab := common.ToKebabCase("HelloWorld")  // "hello-world"

// 字符串清理
stripped := common.StripTags("<p>Hello</p>") // "Hello"

// 字符串分割和连接
parts := common.SplitStr("a,b,c", ",")
trimmed := common.SplitAndTrim(" a , b , c ", ",")
joined := common.Join([]string{"a", "b", "c"}, ",")

// 字符串替换
replaced := common.ReplaceAll("hello", "l", "L")    // "heLLo"
once := common.ReplaceOnce("hello", "l", "L")       // "HeLlo"

// 字符串统计
count := common.CountStr("hello world", "l") // 3
chars := common.CountChars("hello")         // map[h:1 e:1 l:2 o:2]

// 字符串反转
reversed := common.ReverseStr("hello") // "olleh"

// 字符串填充和默认值
padded := common.LeftPad("1", 3, "0")   // "001"
padded := common.RightPad("1", 3, "0")  // "100"
center := common.Center("1", 3, "0")   // "010"
def := common.DefaultIfBlank("", "default")    // "default"
def = common.DefaultIfEmpty("", "default")     // "default"
```

### 字节操作

```go
import "sin/common"

// 字节基本操作
common.ReverseBytes(data)      // 原地反转
isEmpty := common.IsBytesEmpty(data)
equal := common.BytesEqual(a, b)
cloned := common.CloneBytes(data)

// 整数与字节转换（大端序）
bytes := common.Int16ToBytes(123)
value := common.BytesToInt16(bytes)

bytes = common.Int32ToBytes(123456)
value = common.BytesToInt32(bytes)

bytes = common.Int64ToBytes(123456789)
value = common.BytesToInt64(bytes)

// 浮点数与字节转换（IEEE 754）
bytes = common.Float32ToBytes(3.14)
value = common.BytesToFloat32(bytes)

bytes = common.Float64ToBytes(3.14159)
value = common.BytesToFloat64(bytes)

// 十六进制编码
hexStr := common.BytesToHex([]byte{0x01, 0x02}) // "0102"
data, err := common.HexToBytes("0102")
data := common.MustHexToBytes("0102") // 失败会panic

// 字节分割和拼接
chunks := common.SplitBytes([]byte{1,2,3,4,5}, 2) // [][]byte{{1,2},{3,4},{5}}
result := common.ConcatBytes([]byte{1}, []byte{2,3}) // []byte{1,2,3}

// 字节查找和统计
idx := common.IndexByte([]byte{1,2,3}, 2)     // 1
lastIdx := common.LastIndexByte([]byte{1,2,3,2}, 2) // 3
count := common.CountBytes([]byte{1,2,2,2}, 2)  // 3

// 字节填充和修剪
padded := common.PadLeft([]byte{1,2}, 4, 0x00)   // []byte{0x00, 0x00, 1, 2}
padded = common.PadRight([]byte{1,2}, 4, 0x00)  // []byte{1, 2, 0x00, 0x00}
trimmed := common.TrimLeft([]byte{0, 0, 1, 2}, 0)  // []byte{1, 2}
trimmed = common.TrimRight([]byte{1, 2, 0, 0}, 0) // []byte{1, 2}
trimmed = common.Trim([]byte{0, 1, 2, 0}, 0)       // []byte{1, 2}
```

### 数字处理

```go
import "sin/common"

// 数字精度控制
rounded := common.RoundFloat(3.14159, 2)  // 3.14
accumulated := common.Accumulate(0.1, 0.2) // 0.3 (避免浮点误差)

// 数字格式化
formatted := common.FormatNumber(1000000) // "1,000,000"

// 数字转中文
chinese := common.NumberToChinese(123) // "一百二十三"

// 数字判断
isPositive := common.IsPositive(10)      // true
isNegative := common.IsNegative(-10)     // true
isZero := common.IsZero(0)              // true

// 数字转换
parseInt := common.MustParseInt("123")
parseFloat := common.MustParseFloat("3.14")
```

### 切片操作

```go
import "sin/common"

// 切片查找
idx, found := common.Find([]int{1,2,3}, 2) // idx=1, found=true
exists := common.Exist([]int{1,2,3}, 2)     // true
contains := common.Contains([]int{1,2,3}, 2) // true

// 切片反转
reversed := common.Reverse([]int{1,2,3}) // []int{3,2,1}

// 切片去重
unique := common.Unique([]int{1,2,2,3}) // []int{1,2,3}

// 切片删除
removed := common.Remove([]int{1,2,3}, 1) // []int{2,3}
removedAll := common.RemoveAll([]int{1,2,1,3}, 1) // []int{2,3}

// 切片过滤
filtered := common.Filter([]int{1,2,3,4}, func(v int) bool {
    return v%2 == 0
}) // []int{2,4}

// 切片转换
mapped := common.Map([]int{1,2,3}, func(v int) any {
    return v * 2
}) // []any{2,4,6}

// 切片归约
sum := common.Reduce([]int{1,2,3}, 0, func(acc, v int) int {
    return acc + v
}) // 6

// 切片统计
count := common.Count([]int{1,2,2,3}, 2) // 2
maxVal := common.Max([]int{1,2,3})       // 3
minVal := common.Min([]int{1,2,3})       // 1

// 切片判断
any := common.Any([]int{1,2,3}, func(v int) bool {
    return v > 2
}) // true
all := common.All([]int{1,2,3}, func(v int) bool {
    return v > 0
}) // true

// 切片分块
chunks := common.Chunk([]int{1,2,3,4,5}, 2) // [][]int{{1,2},{3,4},{5}}

// 切片求和
total := common.Sum([]int{1,2,3}) // 6
```

### 单飞模式（防止缓存击穿）

```go
import "sin/common"

var group singleFlight.CallGroup

// 同步调用
result, err := group.Do("user:123", func() (any, error) {
    // 只会执行一次，其他并发请求会等待并共享结果
    return getUserFromDB(123)
})

// 带超时的调用
result, err := group.DoWithTimeout("user:123", func() (any, error) {
    return getUserFromDB(123)
}, 5*time.Second)

// 异步调用
ch := group.DoChan("user:123", func() (any, error) {
    return getUserFromDB(123)
})

select {
case result := <-ch:
    fmt.Println(result.Val, result.Err)
case <-time.After(5 * time.Second):
    fmt.Println("timeout")
}

// 查看状态
size := group.Size()          // 当前正在进行的调用数量
keys := group.Keys()          // 当前正在进行的所有key

// 强制删除key（谨慎使用）
group.Forget("user:123")

// 等待所有调用完成
group.Wait()
```

### 工具函数

```go
import "sin/common"

// 类型判断
isNil := common.IsNil(nil)       // true
isZero := common.IsZero(0)       // true
typeName := common.GetType(123)  // "int"

// 空值检查
isEmpty := common.IsEmpty("")      // true
isBlank := common.IsBlank("  ")    // true

// 值拷贝
copied := common.CopyValue(original)

// API 响应封装
apiJson := common.NewApiJson(200, "success", data)
apiJson := common.NewSuccessApiJson(data)
apiJson := common.NewFailApiJson("error message")

// 使用 API JSON
w.Header().Set("Content-Type", "application/json")
w.Write(apiJson.ToJson())
```

### 异步任务管理器

```go
import "sin/common"

// 创建管理器（最大 10 个并发）
am := common.NewAsyncManager(10)
defer am.Shutdown(30 * time.Second)

// 异步执行任务
am.Go(func() {
    // 异步任务逻辑
    fmt.Println("任务执行中...")
})

// 带超时的异步执行
am.GoWithContext(func(ctx context.Context) {
    // 异步任务逻辑，可以监听 ctx.Done()
    select {
    case <-time.After(2 * time.Second):
        fmt.Println("任务完成")
    case <-ctx.Done():
        fmt.Println("任务超时或取消")
    }
}, 5*time.Second)

// 等待所有任务完成
am.Wait()

// 获取统计信息
stats := am.GetStats()
fmt.Printf("总任务: %v, 活跃: %v, 完成: %v\n",
    stats["total_tasks"], stats["active_tasks"], stats["completed_tasks"])

// 使用全局单例
asyncMgr := common.GetGlobalAsyncManager()
asyncMgr.Go(func() {
    // 使用全局管理器执行异步任务
})
```

### 周期性去重管理器

```go
import "sin/common"

// 创建配置
cfg := common.DefaultDedupConfig()
cfg.RedisKeyPrefix = "myapp:dedup:"
cfg.PeriodHours = 4  // 4小时周期

// 创建去重管理器
dm, err := common.NewDedupManager(cfg)
if err != nil {
    log.Fatal(err)
}

// 检查内容是否已处理
if dm.IsContentOnce("signal:BTC:1d:up") {
    // 首次出现，发送信号
    sendSignal()
}

// 不同内容可以重复处理
if dm.IsContentOnce("signal:ETH:1d:up") {
    // 不同的内容，也会处理
    sendSignal()
}

// 相同内容不会重复处理
if !dm.IsContentOnce("signal:BTC:1d:up") {
    // 已经处理过，跳过
}

// 获取当前周期已处理的内容数量
count := dm.GetCurrentPeriodContentCount()
fmt.Printf("当前周期已处理 %d 条内容\n", count)

// 获取统计信息
stats := dm.GetStats()
fmt.Printf("当前周期: %s, 存储模式: %s\n",
    stats["current_period"], stats["storage_mode"])

// 计算周期 key
periodKey := common.CalculatePeriodKey(time.Now(), 4)
fmt.Printf("周期 key: %s\n", periodKey)  // "2024-01-15-08"
```

### 事件总线

```go
import "sin/common"

// 创建事件总线
bus := common.NewEventBus()

// 订阅事件
bus.Subscribe("data.fetched", func(e common.Event) {
    event := e.(*events.DataFetchedEvent)
    fmt.Printf("收到数据: %s\n", event.Symbol)
})

// 异步订阅
bus.SubscribeAsync("signal.generated", func(e common.Event) {
    sg := e.(*events.SignalGeneratedEvent)
    sendNotification(sg.Signal)
})

// 发布事件
event := &events.DataFetchedEvent{
    Symbol:   "BTCUSDT",
    Interval: "1d",
    Data:     candles,
}
bus.Publish(event)

// 带超时的发布
success := bus.PublishWithTimeout(event, 5*time.Second)
if !success {
    fmt.Println("部分处理器执行超时")
}

// 获取订阅者数量
count := bus.GetSubscriberCount("data.fetched")
fmt.Printf("订阅者数量: %d\n", count)
```

### 组合使用：异步任务 + 去重 + 事件

```go
import "sin/common"

// 初始化组件
bus := common.NewEventBus()
asyncMgr := common.GetGlobalAsyncManager()
cfg := common.DefaultDedupConfig()
dm, _ := common.NewDedupManager(cfg)

// 订阅信号生成事件
bus.SubscribeAsync("signal.generated", func(e common.Event) {
    sg := e.(*events.SignalGeneratedEvent)

    // 去重检查
    dedupKey := fmt.Sprintf("%s:%s:%s", sg.SignalType, sg.Symbol, sg.Interval)
    if !dm.IsContentOnce(dedupKey) {
        // 使用异步管理器发送通知（避免阻塞）
        asyncMgr.Go(func() {
            sendNotification(sg)
        })
    }
})

// 在异步任务中发布事件
asyncMgr.Go(func() {
    // 分析数据
    signal := analyzeMarketData()

    // 发布事件
    bus.Publish(&events.SignalGeneratedEvent{
        SignalType: "MACD",
        Symbol:     "BTC",
        Interval:   "1d",
        Direction:  "up",
    })
})
```

## API 文档

### 日志相关

| 函数 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `NewSinLog(path string)` | 创建新日志实例 | 日志路径 | `*SinLog` |
| `InfoLog(v ...any)` | 输出INFO级别日志 | 可变参数 | - |
| `InfoLogf(format string, v ...any)` | 输出格式化INFO日志 | 格式化字符串和参数 | - |
| `ErrorLog(v ...any)` | 输出ERROR级别日志 | 可变参数 | - |
| `ErrorLogf(format string, v ...any)` | 输出格式化ERROR日志 | 格式化字符串和参数 | - |
| `Panic(v ...any)` | 输出PANIC并panic | 可变参数 | - |
| `RecoverTrace(r any)` | 恢复并打印调用栈 | recover返回值 | - |
| `SetLogDir(dir string)` | 设置日志目录 | 目录路径 | error |
| `SetAfterInfo(after AfterInfo)` | 设置全局回调 | 回调函数 | - |

### 加密相关

| 函数 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `Md5Encode(str string)` | MD5哈希字符串 | 字符串 | 哈希值 |
| `Md5Bytes(data []byte)` | MD5哈希字节数组 | 字节数组 | 哈希值 |
| `Md5File(filepath string)` | MD5哈希文件 | 文件路径 | 哈希值, error |
| `Sha1Encode(str string)` | SHA1哈希字符串 | 字符串 | 哈希值 |
| `Sha256Encode(str string)` | SHA256哈希字符串 | 字符串 | 哈希值 |
| `Sha512Encode(str string)` | SHA512哈希字符串 | 字符串 | 哈希值 |
| `AES128CBCEncrypt(text, key, iv []byte)` | AES加密 | 明文、密钥、IV | 密文, error |
| `AES128CBCDecrypt(text string, key, iv []byte)` | AES解密 | 密文、密钥、IV | 明文, error |
| `BytesToHex(data []byte)` | 字节转十六进制 | 字节数组 | 十六进制字符串 |
| `HexToBytes(hexStr string)` | 十六进制转字节 | 十六进制字符串 | 字节数组, error |

### 字符串相关

| 函数 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `PathToList(pathPattern string)` | 路径分割为节点 | 路径模式 | 节点切片 |
| `GetStringLength(s string)` | 字符串长度（支持中文） | 字符串 | 字符数 |
| `FirstNChars(s string, n int)` | 获取前N个字符 | 字符串、数量 | 截取后字符串 |
| `Substr(s string, start, length int)` | 截取字符串 | 字符串、起始、长度 | 截取后字符串 |
| `ToCamelCase(s string)` | 转驼峰命名 | 字符串 | 驼峰字符串 |
| `ToSnakeCase(s string)` | 转下划线命名 | 字符串 | 下划线字符串 |
| `IsBlank(str string)` | 检测是否空（忽略空格） | 字符串 | bool |
| `ReverseStr(s string)` | 反转字符串 | 字符串 | 反转后字符串 |

### 字节相关

| 函数 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `ReverseBytes(data []byte)` | 反转字节数组 | 字节数组 | - |
| `CloneBytes(data []byte)` | 克隆字节数组 | 字节数组 | 新字节数组 |
| `BytesEqual(a, b []byte)` | 比较字节数组 | 两个字节数组 | bool |
| `Int32ToBytes(val int32)` | int32转字节 | int32值 | 4字节字节数组 |
| `BytesToInt32(data []byte)` | 字节转int32 | 字节数组 | int32值 |
| `SplitBytes(data []byte, chunkSize int)` | 分割字节数组 | 字节数组、块大小 | 字节切片 |
| `ConcatBytes(data ...[]byte)` | 拼接字节数组 | 可变字节数组参数 | 拼接后字节数组 |

### 切片相关

| 函数 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `Find(slice []T, target T)` | 查找元素索引 | 切片、目标 | 索引、是否找到 |
| `Exist(slice []T, target T)` | 判断元素是否存在 | 切片、目标 | bool |
| `Reverse(slice []T)` | 反转切片 | 切片 | 反转后切片 |
| `Unique(slice []T)` | 去重 | 切片 | 去重后切片 |
| `Filter(slice []T, fn func(T) bool)` | 过滤 | 切片、过滤函数 | 过滤后切片 |
| `Map(slice []T, fn func(T) any)` | 转换 | 切片、转换函数 | 切片 |
| `Sum(slice []int)` | 求和 | 整数切片 | 总和 |
| `Max(slice []int)` | 最大值 | 整数切片 | 最大值 |
| `Min(slice []int)` | 最小值 | 整数切片 | 最小值 |

### 单飞模式

| 方法 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `Do(key string, callback Callback)` | 同步调用 | key、回调函数 | 结果、error |
| `DoChan(key string, callback Callback)` | 异步调用 | key、回调函数 | 结果channel |
| `DoWithTimeout(key, callback, timeout)` | 超时调用 | key、回调、超时 | 结果、error |
| `Size()` | 当前调用数量 | - | 数量 |
| `Keys()` | 当前所有key | - | key切片 |
| `Forget(key string)` | 删除key | key | - |
| `Wait()` | 等待所有完成 | - | - |

### 数字相关

| 函数 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `RoundFloat(value float64, precision int)` | 四舍五入 | 数值、精度 | 四舍五入后数值 |
| `FormatNumber(n int)` | 格式化数字 | 整数 | 格式化字符串 |
| `NumberToChinese(n int)` | 数字转中文 | 整数 | 中文字符串 |
| `IsPositive(n float64)` | 判断是否正数 | 数值 | bool |
| `IsNegative(n float64)` | 判断是否负数 | 数值 | bool |
| `IsZero(n float64)` | 判断是否为零 | 数值 | bool |

### 异步任务管理器相关

| 函数/方法 | 说明 | 参数 | 返回值 |
|----------|------|------|--------|
| `NewAsyncManager(maxGoroutineNum int)` | 创建异步管理器 | 最大并发数 | `*AsyncManager` |
| `GetGlobalAsyncManager()` | 获取全局单例 | - | `*AsyncManager` |
| `am.Go(fn func())` | 异步执行任务 | 任务函数 | - |
| `am.GoWithContext(fn func(context.Context), timeout)` | 带超时异步执行 | 任务函数、超时 | - |
| `am.Wait()` | 等待所有任务完成 | - | - |
| `am.Shutdown(timeout)` | 优雅关闭 | 超时时间 | error |
| `am.GetStats()` | 获取统计信息 | - | `map[string]any` |
| `am.IsActive()` | 检查是否活跃 | - | bool |
| `am.GetMaxGoroutineNum()` | 获取最大并发数 | - | int |

### 周期性去重管理器相关

| 函数/方法 | 说明 | 参数 | 返回值 |
|----------|------|------|--------|
| `DefaultDedupConfig()` | 获取默认配置 | - | `Config` |
| `NewDedupManager(config)` | 创建去重管理器 | 配置对象 | `*DedupManager`, error |
| `dm.IsContentOnce(content)` | 检查内容是否首次出现 | 内容标识 | bool |
| `dm.HasContent(period, content)` | 检查内容是否存在 | 周期、内容 | bool |
| `dm.GetCurrentPeriodContentCount()` | 获取当前周期内容数量 | - | int |
| `dm.GetPeriodContentCount(period)` | 获取指定周期内容数量 | 周期 | int |
| `dm.ClearPeriod(period)` | 清空指定周期 | 周期 | - |
| `dm.Reset()` | 重置所有记录 | - | - |
| `dm.Cleanup(periodsBefore)` | 清理过期记录 | 保留周期数 | - |
| `dm.GetStats()` | 获取统计信息 | - | `map[string]any` |
| `dm.SetRedisClient(client)` | 设置 Redis 客户端 | Redis 客户端 | error |
| `CalculatePeriodKey(t, periodHours)` | 计算周期 key | 时间、周期小时数 | string |

### 事件总线相关

| 函数/方法 | 说明 | 参数 | 返回值 |
|----------|------|------|--------|
| `NewEventBus()` | 创建事件总线 | - | `*EventBus` |
| `bus.Subscribe(eventType, handler)` | 订阅事件 | 事件类型、处理器 | - |
| `bus.SubscribeAsync(eventType, handler)` | 异步订阅 | 事件类型、处理器 | - |
| `bus.Unsubscribe(eventType)` | 取消订阅 | 事件类型 | - |
| `bus.Publish(event)` | 发布事件 | 事件对象 | - |
| `bus.PublishAsync(event)` | 异步发布事件 | 事件对象 | - |
| `bus.PublishWithTimeout(event, timeout)` | 带超时发布 | 事件、超时 | bool |
| `bus.GetSubscriberCount(eventType)` | 获取订阅者数量 | 事件类型 | int |
| `bus.Clear()` | 清空所有订阅 | - | - |

## 文件结构

```
common/
├── byte.go              # 字节数组处理
│   ├── 字节基本操作（反转、比较、克隆）
│   ├── 整数与字节转换（int16/32/64, uint16/32/64）
│   ├── 浮点与字节转换（float32, float64）
│   ├── 十六进制编码/解码
│   ├── 字节分割和拼接
│   ├── 字节查找和统计
│   └── 字节填充和修剪
│
├── crypto.go            # 加密和哈希
│   ├── MD5 哈希函数（字符串、文件、字节数组）
│   ├── SHA1 哈希函数（字符串、文件、字节数组）
│   ├── SHA256/224 哈希函数
│   ├── SHA512/384 哈希函数
│   └── AES 128位 CBC模式加密解密
│
├── http.go              # HTTP 客户端
│   ├── GET/POST/PUT/DELETE 请求
│   ├── 自定义请求
│   └── 响应处理
│
├── log.go               # 日志系统
│   ├── 基于Uber Zap的高性能日志
│   ├── 按小时自动轮转
│   ├── 彩色控制台输出
│   ├── 多路径日志管理
│   ├── 异常恢复和调用栈追踪
│   └── 自定义回调支持
│
├── number.go            # 数字处理
│   ├── 数字精度控制
│   ├── 数字格式化
│   ├── 数字转中文
│   └── 数字判断
│
├── slice.go             # 切片操作
│   ├── 查找和判断
│   ├── 反转和去重
│   ├── 增删操作
│   ├── 过滤和转换
│   └── 统计计算
│
├── string.go            # 字符串处理
│   ├── 路径和URL处理
│   ├── 分割和拼接
│   ├── 长度和截取（支持中文）
│   ├── 判断和比较
│   ├── 大小写转换
│   ├── 清理和替换
│   └── 统计和反转
│
├── utils.go             # 通用工具
│   ├── 类型判断
│   ├── 空值检查
│   ├── 值拷贝
│   └── API响应封装
│
├── async/               # 异步任务管理器
│   ├── async.go         # AsyncManager 核心实现
│   │   ├── 信号量限制并发数
│   │   ├── Context 超时控制
│   │   ├── 任务统计（总数、活跃数、完成数）
│   │   └── 优雅关闭机制
│   └── async_test.go    # 单元测试
│
├── dedup/               # 周期性去重管理器
│   ├── config.go        # 配置管理
│   │   ├── Config 结构体
│   │   ├── 默认配置
│   │   └── 配置验证
│   ├── dedup.go         # DedupManager 核心实现
│   │   ├── 三级存储策略（Redis/文件/内存）
│   │   ├── 可配置周期（1/2/3/4/6/8/12/24 小时）
│   │   ├── 并发安全（读写锁）
│   │   ├── 异步持久化
│   │   └── 自动清理过期数据
│   └── dedup_test.go    # 单元测试
│
├── events/              # 事件总线
│   ├── events.go        # EventBus 核心实现
│   │   ├── 发布-订阅模式
│   │   ├── 异步处理
│   │   ├── 并发安全
│   │   └── 8种预定义事件类型
│   └── events_test.go   # 单元测试
│
├── output/              # 通知输出
│   ├── dingding.go      # 钉钉通知
│   ├── email.go         # 邮件通知
│   ├── iyuu.go          # IYUU 通知
│   └── serverJ.go       # Server酱通知
│
└── singleFlight/        # 单飞模式
    ├── Call.go          # 调用结构体
    └── CallGroup.go     # 调用组管理
```

## 示例代码

### 完整的 Web 服务示例

```go
package main

import (
    "net/http"
    "sin/common"
)

func main() {
    // 设置日志目录
    common.SetLogDir("./logs")

    // 创建日志实例
    logger := common.NewSinLog("webapp")

    logger.InfoLog("启动 Web 服务")

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        logger.Infof("收到请求: %s %s", r.Method, r.URL.Path)
        w.Write([]byte("Hello, World!"))
    })

    http.HandleFunc("/api/user/:id", func(w http.ResponseWriter, r *http.Request) {
        id := common.GetSplitLast(r.URL.Path, "/")
        logger.Infof("查询用户: %s", id)

        // 使用单飞模式防止缓存击穿
        var group singleFlight.CallGroup
        result, err := group.Do("user:"+id, func() (any, error) {
            // 模拟数据库查询
            return map[string]string{"id": id, "name": "User " + id}, nil
        })

        if err != nil {
            logger.ErrorLogf("查询失败: %v", err)
            http.Error(w, err.Error(), 500)
            return
        }

        data := result.(map[string]string)
        apiJson := common.NewSuccessApiJson(data)
        w.Header().Set("Content-Type", "application/json")
        w.Write(apiJson.ToJson())
    })

    http.ListenAndServe(":8080", nil)
}
```

### 使用单飞模式防止缓存击穿

```go
package main

import (
    "sync"
    "time"
    "sin/common"
)

var (
    group  singleFlight.CallGroup
    cache  = make(map[string]string)
    cacheMu sync.RWMutex
)

func getUserData(userID string) (string, error) {
    // 先读缓存
    cacheMu.RLock()
    if data, ok := cache[userID]; ok {
        cacheMu.RUnlock()
        return data, nil
    }
    cacheMu.RUnlock()

    // 使用单飞模式防止缓存击穿
    result, err := group.Do("user:"+userID, func() (any, error) {
        // 模拟耗时操作（如数据库查询）
        time.Sleep(time.Second)
        return "data-from-db-for-" + userID, nil
    })

    if err != nil {
        return "", err
    }

    // 更新缓存
    data := result.(string)
    cacheMu.Lock()
    cache[userID] = data
    cacheMu.Unlock()

    return data, nil
}

func main() {
    // 模拟100个并发请求
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            data, err := getUserData("user-123")
            if err != nil {
                common.ErrorLogf("Error: %v", err)
                return
            }
            common.InfoLogf("Got data: %s", data)
        }()
    }
    wg.Wait()
}
```

### 字节转换示例

```go
package main

import (
    "fmt"
    "sin/common"
)

func main() {
    // 整数转字节
    num := int32(123456)
    bytes := common.Int32ToBytes(num)
    fmt.Printf("整数转字节: %d -> %v\n", num, bytes)

    // 字节转整数
    restored := common.BytesToInt32(bytes)
    fmt.Printf("字节转整数: %v -> %d\n", bytes, restored)

    // 浮点数转字节
    f := float32(3.14159)
    bytes = common.Float32ToBytes(f)
    fmt.Printf("浮点数转字节: %f -> %v\n", f, bytes)

    // 字节转浮点数
    restoredF := common.BytesToFloat32(bytes)
    fmt.Printf("字节转浮点数: %v -> %f\n", bytes, restoredF)

    // 十六进制编码
    hexStr := common.BytesToHex([]byte{0x01, 0x02, 0xFF})
    fmt.Printf("字节转十六进制: %v -> %s\n", []byte{0x01, 0x02, 0xFF}, hexStr)

    // 十六进制解码
    data, _ := common.HexToBytes("0102FF")
    fmt.Printf("十六进制转字节: %s -> %v\n", "0102FF", data)
}
```

## 性能考虑

### 日志性能
- Zap 是零分配的高性能日志库
- 按小时轮转文件，自动清理旧文件
- 在高频场景下建议使用合适的日志级别

### 单飞模式性能
- 使用互斥锁和 WaitGroup 实现高效的并发控制
- 调用完成后自动清理，避免内存泄漏
- 适用于防止缓存击穿，但不适合所有并发场景

### 字节操作性能
- 所有转换使用大端序网络字节序
- 字节拼接预分配总容量，避免多次内存分配
- CloneBytes 创建深拷贝，避免数据竞争

## 注意事项

1. **日志目录**: 确保日志目录有写入权限，磁盘空间充足
2. **加密密钥**: 生产环境应使用安全的密钥管理方案，不应硬编码
3. **单飞模式**: 适用于热点数据的缓存击穿场景，不适用于所有并发
4. **HTTP客户端**: 注意设置超时时间，避免长时间阻塞
5. **切片操作**: 泛型函数会引入类型断言开销
6. **字节序**: 所有转换使用大端序，与其他系统集成时需注意字节序匹配
7. **浮点精度**: 浮点数转换使用 IEEE 754 格式，注意精度问题

## 依赖说明

### Uber Zap
- 高性能结构化日志库
- 支持多种日志级别（Debug, Info, Warn, Error, Panic）
- 零分配日志记录
- 支持多种输出格式和编码

### Viper
- 配置管理库
- 支持多种配置格式（JSON, YAML, TOML 等）
- 支持环境变量和命令行参数
- 用于日志目录配置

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

## 代码贡献

欢迎为 sin/common 项目贡献代码！在提交 PR 之前，请确保遵循以下规范：

### 开发流程

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 提交 Pull Request

### 代码规范

- 遵循 Go 代码风格指南
- 为公共 API 添加中文注释
- 为新功能添加单元测试
- 确保所有测试通过 (`go test -v ./...`)
- 测试覆盖率不低于 80%

### 提交信息规范

提交信息格式：

```
<type>: <subject>

<body>

<footer>
```

Type 类型：
- `feat`: 新功能
- `fix`: 修复 Bug
- `docs`: 文档更新
- `style`: 代码格式调整
- `refactor`: 代码重构
- `test`: 测试相关
- `chore`: 构建/工具链相关

示例：

```
feat: 添加周期性去重管理器

- 支持可配置周期（1/2/3/4/6/8/12/24 小时）
- 三级存储策略（Redis/文件/内存）
- 并发安全（读写锁保护）

Closes #123
```

## 许可

MIT License

## 更新日志

### v3.0 (最新)
- ✅ **并发安全改造**：pkg/log 和 dedup/config 完成并发安全优化
- ✅ **锁分离设计**：避免死锁，提高并发性能
- ✅ **原子操作**：使用 atomic.Value 保护简单状态
- ✅ **值语义配置**：配置对象不可变，天然并发安全
- ✅ **文档更新**：补充并发安全使用说明

### v1.1.0
- ✅ 新增异步任务管理器（async/）
  - Goroutine 池，防止 goroutine 泄漏
  - 信号量限制并发数
  - Context 超时控制
  - 任务统计和监控
  - 优雅关闭机制
- ✅ 新增周期性去重管理器（dedup/）
  - 支持可配置周期（1/2/3/4/6/8/12/24 小时）
  - 三级存储策略（Redis/文件/内存）
  - 并发安全（读写锁保护）
  - 异步持久化
  - 自动清理过期数据
- ✅ 新增事件总线（events/）
  - 发布-订阅模式
  - 异步处理支持
  - 并发安全
  - 8种预定义事件类型
- ✅ 完善 README.md 文档

### v1.0.0
- ✅ 完善日志系统，支持按小时轮转和彩色输出
- ✅ 添加完整的加密哈希算法
- ✅ 添加字节操作工具
- ✅ 添加单飞模式实现
- ✅ 添加切片操作工具
- ✅ 完善字符串处理功能
- ✅ 添加数字处理工具
- ✅ 统一代码风格和注释规范
