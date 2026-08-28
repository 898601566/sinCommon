# sinCommon - 通用工具库

sinCommon 是 Sin 框架的基础工具库，提供各模块通用的工具函数和基础组件。

**仓库地址**: https://github.com/898601566/sinCommon

## 功能特性

- ✅ **日志系统**: 基于 Uber Zap 的高性能日志，支持按小时轮转、彩色输出、多路径管理
- ✅ **加密工具**: MD5/SHA1/SHA224/SHA256/SHA384/SHA512 哈希算法，AES 128位 CBC模式加密解密
- ✅ **HTTP 客户端**: GET/POST 请求封装、连接池、代理支持、gzip 自动解压
- ✅ **字符串处理**: 路径处理、分割拼接、长度截取（支持中文）、大小写转换、清理替换
- ✅ **字节操作**: 字节转换、编码解码、分割拼接、填充修剪
- ✅ **数字处理**: 数字转换、价格格式化、精度控制、百分比转换
- ✅ **时间处理**: 日期时间格式化、日期计算、周期 key 生成
- ✅ **切片操作**: 泛型切片的增删改查、统计、转换
- ✅ **单飞模式**: 防止缓存击穿的并发控制，支持同步/异步/超时调用
- ✅ **异步任务管理**: Goroutine 池，防止 goroutine 泄漏，支持并发限制和优雅关闭
- ✅ **周期性去重**: 支持可配置周期的去重管理，三级存储策略（Redis/文件/内存）
- ✅ **事件总线**: 发布-订阅模式的事件系统，支持异步处理和并发安全
- ✅ **通知输出**: 钉钉、邮件、IYUU、Server酱消息推送
- ✅ **工具函数**: 类型判断、空值检查、API 响应封装

## 安装

```bash
go get github.com/898601566/sinCommon
```

国内用户建议配置模块代理：

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

### 子包导入路径

本库按功能拆分为多个子包，按需导入：

| 功能 | 导入路径 | 包名 |
|------|----------|------|
| 日志系统 | `github.com/898601566/sinCommon/log` | `log` |
| 加密哈希 | `github.com/898601566/sinCommon/crypto` | `crypto` |
| HTTP 客户端 | `github.com/898601566/sinCommon/sinhttp` | `sinhttp` |
| 字符串处理 | `github.com/898601566/sinCommon/str` | `str` |
| 字节操作 | `github.com/898601566/sinCommon/sinbyte` | `sinbyte` |
| 数字处理 | `github.com/898601566/sinCommon/num` | `num` |
| 时间处理 | `github.com/898601566/sinCommon/sintime` | `sintime` |
| 切片操作 | `github.com/898601566/sinCommon/slice` | `slice` |
| 工具函数 | `github.com/898601566/sinCommon/util` | `util` |
| 异步任务管理 | `github.com/898601566/sinCommon/async` | `async` |
| 周期性去重 | `github.com/898601566/sinCommon/dedup` | `dedup` |
| 事件总线 | `github.com/898601566/sinCommon/events` | `events` |
| 单飞模式 | `github.com/898601566/sinCommon/singleflight` | `singleFlight` |
| 通知输出 | `github.com/898601566/sinCommon/output` | `output` |

与标准库或内置类型重名的 `http`、`byte`、`time` 已加 `sin` 前缀（`sinhttp`、`sinbyte`、`sintime`），直接导入即可，无需别名：

```go
import (
    "github.com/898601566/sinCommon/sinhttp"
    "github.com/898601566/sinCommon/sinbyte"
    "github.com/898601566/sinCommon/sintime"
)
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

**日志系统 (log)**
- ✅ 日志实例映射使用读写锁保护
- ✅ 回调函数更新使用独立锁保护
- ✅ 清理日期使用原子操作
- ✅ 防止死锁的锁分离设计

**配置管理 (dedup/config)**
- ✅ 配置结构体采用值语义
- ✅ 不可变配置对象，天然并发安全

### 并发安全使用指南

```go
import (
    "github.com/898601566/sinCommon/dedup"
    "github.com/898601566/sinCommon/log"
)

// ✓ 安全：多个 goroutine 可以同时使用日志
go func() {
    log.InfoLog("goroutine 1")
}()

go func() {
    log.InfoLog("goroutine 2")
}()

// ✓ 安全：每个 goroutine 创建独立的日志实例
for i := 0; i < 10; i++ {
    go func(id int) {
        logger := log.NewSinLog(fmt.Sprintf("worker/%d", id))
        logger.InfoLog("working")
    }(i)
}

// ✓ 安全：配置对象通过值传递
cfg := dedup.DefaultConfig()
cfg.PeriodHours = 4
dm, _ := dedup.NewDedupManager(cfg)
```

## 使用指南

### 日志系统

```go
import "github.com/898601566/sinCommon/log"

// 使用包级默认日志
log.InfoLog("这是一条信息日志")
log.ErrorLogf("错误: %s", err)
log.Print("输出到控制台")

// 创建自定义路径的日志实例
logger := log.NewSinLog("myapp/module")
logger.InfoLog("模块日志")
logger.SetAfterInfo(func(format string, v ...any) {
    // 自定义日志输出后的处理
})

// 设置日志目录
log.SetLogDir("./logs")

// 异常恢复和调用栈追踪
defer func() {
    if r := recover(); r != nil {
        log.RecoverTrace(r)
    }
}()
```

### 加密工具

```go
import "github.com/898601566/sinCommon/crypto"

// MD5 哈希
hash := crypto.Md5Encode("password")
hashBytes := crypto.Md5Bytes([]byte("password"))

// SHA 哈希系列
sha1 := crypto.Sha1Encode("data")
sha256 := crypto.Sha256Encode("data")
sha512 := crypto.Sha512Encode("data")

// 文件哈希
hash, err := crypto.Md5File("/path/to/file")
hash, err = crypto.Sha256File("/path/to/file")

// AES 128位 CBC模式加密解密
key := []byte("1234567890123456") // 16字节密钥
iv := []byte("1234567890123456")  // 16字节初始化向量

encrypted, err := crypto.AES128CBCEncrypt([]byte("plaintext"), key, iv)
decrypted, err := crypto.AES128CBCDecrypt(encrypted, key, iv)
```

### HTTP 客户端

```go
import "github.com/898601566/sinCommon/sinhttp"

// 发送 GET 请求（内部使用连接池，自动处理 gzip 解压）
data := sinhttp.Get("http://example.com/api")

// 发送 POST 请求
data = sinhttp.Post("http://example.com/api", jsonData, "application/json")

// 通过代理发送 GET 请求（携带自定义 Header）
data = sinhttp.ProxyGet("http://example.com/api", map[string]string{
    "Authorization": "Bearer token",
})

// 获取共享连接池客户端，配合标准库使用
client := sinhttp.GetSharedClient()

// 查看连接池统计信息
stats := sinhttp.GetHTTPStats()
```

### 字符串处理

```go
import "github.com/898601566/sinCommon/str"

// 路径和URL处理
parts := str.PathToList("/api/v1/users")
path := str.ExtractPath("http://example.com/api/users")
port := str.GetPort("example.com:8080")

// 字符串分割和拼接
placeholders := str.GetPlaceholder(3, ",") // "?,?,?"
first := str.GetSplitFirst("a:b:c", ":")  // "a"
last := str.GetSplitLast("a:b:c", ":")    // "c"
result := str.Connect("a", "b", "c")      // "abc"

// 字符串长度和截取（支持中文）
length := str.GetStringLength("你好世界") // 4
first3 := str.FirstNChars("你好世界", 2)  // "你好"
last2 := str.LastNChars("你好世界", 2)    // "世界"
substr := str.Substr("你好世界", 1, 2)    // "好世"

// 字符串判断
isBlank := str.IsBlank("  ")        // true
notBlank := str.IsNotBlank("a")     // true
anyBlank := str.IsAnyBlank("", "a", " ") // true
isEmpty := str.IsEmpty("")          // true

// 大小写转换（支持中文）
upper := str.ToUpperCase("hello")       // "HELLO"
lower := str.ToLowerCase("HELLO")       // "hello"
swap := str.SwapCase("HelloWorld")      // "hELLOwORLD"
camel := str.ToCamelCase("hello_world") // "helloWorld"（小驼峰）
snake := str.ToSnakeCase("HelloWorld")  // "hello_world"
kebab := str.ToKebabCase("HelloWorld")  // "hello-world"

// 字符串清理
stripped := str.StripTags("<p>Hello</p>") // "Hello"

// 字符串分割和连接
parts = str.SplitStr("a,b,c", ",")
trimmed := str.SplitAndTrim(" a , b , c ", ",")
joined := str.Join([]string{"a", "b", "c"}, ",")

// 字符串替换
replaced := str.ReplaceAll("hello", "l", "L") // "heLLo"
once := str.ReplaceOnce("hello", "l", "L")    // "heLlo"（仅替换第一次出现）

// 字符串统计
count := str.CountStr("hello world", "l") // 3
chars := str.CountChars("hello")          // map[h:1 e:1 l:2 o:2]

// 字符串反转
reversed := str.ReverseStr("hello") // "olleh"

// 字符串填充和默认值
padded := str.LeftPad("1", 3, "0")            // "001"
padded = str.RightPad("1", 3, "0")            // "100"
center := str.Center("1", 3, "0")             // "010"
def := str.DefaultIfBlank("", "default")      // "default"
def = str.DefaultIfEmpty("", "default")       // "default"
```

### 字节操作

```go
import "github.com/898601566/sinCommon/sinbyte"

// 字节基本操作
sinbyte.ReverseBytes(data)       // 原地反转
isEmpty := sinbyte.IsBytesEmpty(data)
equal := sinbyte.BytesEqual(a, b)
cloned := sinbyte.CloneBytes(data)

// 整数与字节转换（大端序）
bytes := sinbyte.Int16ToBytes(123)
value := sinbyte.BytesToInt16(bytes)

bytes = sinbyte.Int32ToBytes(123456)
value = sinbyte.BytesToInt32(bytes)

bytes = sinbyte.Int64ToBytes(123456789)
value = sinbyte.BytesToInt64(bytes)

// 浮点数与字节转换（IEEE 754）
bytes = sinbyte.Float32ToBytes(3.14)
value = sinbyte.BytesToFloat32(bytes)

bytes = sinbyte.Float64ToBytes(3.14159)
value = sinbyte.BytesToFloat64(bytes)

// 十六进制编码
hexStr := sinbyte.BytesToHex([]byte{0x01, 0x02}) // "0102"
data, err := sinbyte.HexToBytes("0102")
data = sinbyte.MustHexToBytes("0102") // 失败会panic

// 字节分割和拼接
chunks := sinbyte.SplitBytes([]byte{1, 2, 3, 4, 5}, 2)      // [][]byte{{1,2},{3,4},{5}}
result := sinbyte.ConcatBytes([]byte{1}, []byte{2, 3})       // []byte{1,2,3}

// 字节查找和统计
idx := sinbyte.IndexByte([]byte{1, 2, 3}, 2)          // 1
lastIdx := sinbyte.LastIndexByte([]byte{1, 2, 3, 2}, 2) // 3
count := sinbyte.CountBytes([]byte{1, 2, 2, 2}, 2)      // 3

// 字节填充和修剪
padded := sinbyte.PadLeft([]byte{1, 2}, 4, 0x00)     // []byte{0x00, 0x00, 1, 2}
padded = sinbyte.PadRight([]byte{1, 2}, 4, 0x00)     // []byte{1, 2, 0x00, 0x00}
trimmed := sinbyte.TrimLeft([]byte{0, 0, 1, 2}, 0)   // []byte{1, 2}
trimmed = sinbyte.TrimRight([]byte{1, 2, 0, 0}, 0)   // []byte{1, 2}
trimmed = sinbyte.Trim([]byte{0, 1, 2, 0}, 0)        // []byte{1, 2}
```

### 数字处理

```go
import "github.com/898601566/sinCommon/num"

// 精度控制
rounded := num.RoundFloat(123.4567, 2)  // 123.46

// 价格格式化（按价格量级自适应小数位数）
priceStr := num.ToPriceS(123.456)  // "123.5"
priceStr = num.ToPriceS(1234.567)  // "1235"

// 百分比转换
percent := num.ToPercent(0.1234, 2)       // "12.34%"
val, err := num.FromPercent("12.34%")     // 0.1234

// 数值计算
total := num.Accumulate(5)                          // 1+2+3+4+5 = 15
avg := num.Avg([]float64{1, 2, 3, 4, 5})           // 3
sum := num.Sum([]float64{1, 2, 3, 4, 5})           // 15
avgV, err := num.AvgSlice(1.5, 2.5, 3.5)           // 2.5（可变参数版本）

// 绝对值与范围控制
absVal := num.Abs(-10)             // 10
absFloat := num.AbsFloat(-3.14)    // 3.14
inRange := num.InRange(5, 1, 10)   // true
clamped := num.Clamp(15, 1, 10)    // 10
```

### 时间处理

```go
import "github.com/898601566/sinCommon/sintime"

// 当前时间
date := sintime.CurrentDate()     // "2026-08-28"
dateTime := sintime.CurrentDateTime()
onlyTime := sintime.CurrentTime()

// 格式化
date = sintime.FormatDate(t)
dateTime = sintime.FormatDateTime(t)

// 日期计算
tomorrow := sintime.AddDays(t, 1)
nextHour := sintime.AddHours(t, 1)
same := sintime.IsSameDay(t1, t2)
today := sintime.IsToday(t)
days := sintime.DaysBetween(t1, t2)

// 周期 key（配合 dedup 使用）
periodKey := sintime.CurrentPeriodKey()
```

### 切片操作

```go
import "github.com/898601566/sinCommon/slice"

// 切片查找
idx, found := slice.Find([]int{1, 2, 3}, 2) // idx=1, found=true
exists := slice.Exist([]int{1, 2, 3}, 2)    // true
contains := slice.Contains([]int{1, 2, 3}, 2) // true

// 切片反转（原地修改，无返回值）
nums := []int{1, 2, 3}
slice.Reverse(nums) // nums 变为 []int{3,2,1}

// 切片去重
unique := slice.Unique([]int{1, 2, 2, 3}) // []int{1,2,3}

// 切片删除
removed := slice.Remove([]int{1, 2, 3}, 1)          // 删除索引1的元素，[]int{1,3}
removedAll := slice.RemoveAll([]int{1, 2, 1, 3}, 1) // 删除所有值为1的元素，[]int{2,3}

// 切片过滤
filtered := slice.Filter([]int{1, 2, 3, 4}, func(v int) bool {
    return v%2 == 0
}) // []int{2,4}

// 切片转换
mapped := slice.Map([]int{1, 2, 3}, func(v int) string {
    return fmt.Sprintf("num-%d", v)
}) // []string{"num-1","num-2","num-3"}

// 切片归约
sum := slice.Reduce([]int{1, 2, 3}, 0, func(acc, v int) int {
    return acc + v
}) // 6

// 切片合并
merged := slice.Merge([]int{1, 2}, []int{3, 4}) // []int{1,2,3,4}

// 切片统计
count := slice.Count([]int{1, 2, 3, 4}, func(v int) bool {
    return v > 2
}) // 2（按条件计数）
maxVal := slice.Max([]int{1, 2, 3}) // 3
minVal := slice.Min([]int{1, 2, 3}) // 1
sum2 := slice.Sum([]int{1, 2, 3})   // 6

// 切片判断
anyMatch := slice.Any([]int{1, 2, 3}, func(v int) bool {
    return v > 2
}) // true
allMatch := slice.All([]int{1, 2, 3}, func(v int) bool {
    return v > 0
}) // true

// 切片分块
chunks := slice.Chunk([]int{1, 2, 3, 4, 5}, 2) // [][]int{{1,2},{3,4},{5}}
```

### 单飞模式（防止缓存击穿）

```go
import "github.com/898601566/sinCommon/singleFlight"

var group singleFlight.CallGroup

// 同步调用
result, err := group.Do("user:123", func() (any, error) {
    // 只会执行一次，其他并发请求会等待并共享结果
    return getUserFromDB(123)
})

// 带超时的调用
result, err = group.DoWithTimeout("user:123", func() (any, error) {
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
size := group.Size()  // 当前正在进行的调用数量
keys := group.Keys()  // 当前正在进行的所有key

// 强制删除key（谨慎使用）
group.Forget("user:123")

// 等待所有调用完成
group.Wait()
```

### 工具函数

```go
import "github.com/898601566/sinCommon/util"

// 类型判断
isNil := util.IsNil(nil)      // true
isZero := util.IsZero(0)      // true
typeName := util.GetType(123) // "int"
equal := util.Equal(a, b)

// 值拷贝
copied := util.CopyValue(original)

// API 响应封装
apiJson := util.NewSuccessApiJson(util.StringMapAny{"id": 123})
failJson := util.NewFailApiJson("error message")

// 使用 API JSON
w.Header().Set("Content-Type", "application/json")
w.Write(apiJson.ToJson())
```

### 异步任务管理器

```go
import "github.com/898601566/sinCommon/async"

// 创建管理器（最大 10 个并发）
am := async.NewAsyncManager(10)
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
asyncMgr := async.GetGlobalAsyncManager()
asyncMgr.Go(func() {
    // 使用全局管理器执行异步任务
})
```

### 周期性去重管理器

```go
import "github.com/898601566/sinCommon/dedup"

// 创建配置
cfg := dedup.DefaultConfig()
cfg.PeriodHours = 4 // 4小时周期

// 创建去重管理器
dm, err := dedup.NewDedupManager(cfg)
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
periodKey := dedup.CalculatePeriodKey(time.Now(), 4)
fmt.Printf("周期 key: %s\n", periodKey) // "2024-01-15-08"
```

### 事件总线

```go
import "github.com/898601566/sinCommon/events"

// 创建事件总线
bus := events.NewEventBus()

// 订阅事件
bus.Subscribe("data.fetched", func(e events.Event) {
    event := e.(*events.DataFetchedEvent)
    fmt.Printf("收到数据: %s\n", event.Symbol)
})

// 异步订阅
bus.SubscribeAsync("signal.generated", func(e events.Event) {
    sg := e.(*events.SignalGeneratedEvent)
    sendNotification(sg.Signal)
})

// 发布事件（使用构造函数创建）
event := events.NewDataFetchedEvent("BTCUSDT", "1d", "binance", candles, 100, 5*time.Second)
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
import (
    "github.com/898601566/sinCommon/async"
    "github.com/898601566/sinCommon/dedup"
    "github.com/898601566/sinCommon/events"
)

// 初始化组件
bus := events.NewEventBus()
asyncMgr := async.GetGlobalAsyncManager()
cfg := dedup.DefaultConfig()
dm, _ := dedup.NewDedupManager(cfg)

// 订阅信号生成事件
bus.SubscribeAsync("signal.generated", func(e events.Event) {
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
    bus.Publish(events.NewSignalGeneratedEvent(signal, "BTC", "1d", "MACD", "up", 0.85))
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
| `AES128CBCEncrypt(text, key, iv []byte)` | AES加密 | 明文、密钥、IV | 密文字符串, error |
| `AES128CBCDecrypt(text string, key, iv []byte)` | AES解密 | 密文、密钥、IV | 明文字符串, error |

### HTTP 相关

| 函数 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `Get(url string)` | GET 请求（连接池 + gzip 解压） | URL | 响应字节 |
| `Post(url, data, contentType)` | POST 请求 | URL、请求体、内容类型 | 响应字节 |
| `ProxyGet(url, header)` | 代理 GET 请求 | URL、请求头 | 响应字节 |
| `RequestByClient(req, client)` | 自定义请求 | 请求对象、HTTP客户端 | 响应字节 |
| `GetSharedClient()` | 获取共享连接池客户端 | - | `*http.Client` |
| `GetSharedProxyClient()` | 获取共享代理客户端 | - | `*http.Client` |
| `GetHTTPStats()` | 获取连接池统计 | - | `map[string]any` |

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
| `ReverseBytes(data []byte)` | 原地反转字节数组 | 字节数组 | - |
| `CloneBytes(data []byte)` | 克隆字节数组 | 字节数组 | 新字节数组 |
| `BytesEqual(a, b []byte)` | 比较字节数组 | 两个字节数组 | bool |
| `Int32ToBytes(val int32)` | int32转字节 | int32值 | 4字节字节数组 |
| `BytesToInt32(data []byte)` | 字节转int32 | 字节数组 | int32值 |
| `BytesToHex(data []byte)` | 字节转十六进制 | 字节数组 | 十六进制字符串 |
| `HexToBytes(hexStr string)` | 十六进制转字节 | 十六进制字符串 | 字节数组, error |
| `SplitBytes(data []byte, chunkSize int)` | 分割字节数组 | 字节数组、块大小 | 字节切片 |
| `ConcatBytes(data ...[]byte)` | 拼接字节数组 | 可变字节数组参数 | 拼接后字节数组 |

### 数字相关

| 函数 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `RoundFloat(val float64, precision int)` | 四舍五入 | 数值、精度 | 四舍五入后数值 |
| `ToPriceS(price float64)` | 价格格式化（自适应小数位） | 价格 | 格式化字符串 |
| `ToPercent(val float64, precision int)` | 小数转百分比字符串 | 数值、精度 | 百分比字符串 |
| `FromPercent(percentStr string)` | 百分比字符串转小数 | 百分比字符串 | 小数, error |
| `Accumulate(num int)` | 1到num的累加和 | 整数 | 累加和 |
| `Abs(x int)` / `AbsFloat(x float64)` | 绝对值 | 数值 | 绝对值 |
| `Clamp(value, min, max)` | 限制数值范围 | 数值、最小、最大 | 限制后数值 |

### 切片相关

| 函数 | 说明 | 参数 | 返回值 |
|------|------|------|--------|
| `Find(slice []T, val T)` | 查找元素索引 | 切片、目标 | 索引、是否找到 |
| `Exist(slice []T, val T)` | 判断元素是否存在 | 切片、目标 | bool |
| `Reverse(slice []T)` | 原地反转切片 | 切片 | - |
| `Unique(slice []T)` | 去重 | 切片 | 去重后切片 |
| `Filter(slice []T, fn func(T) bool)` | 过滤 | 切片、过滤函数 | 过滤后切片 |
| `Map(slice []T, fn func(T) U)` | 转换 | 切片、转换函数 | 转换后切片 |
| `Merge(slices ...[]T)` | 合并多个切片 | 可变切片参数 | 合并后切片 |
| `Count(slice []T, fn func(T) bool)` | 按条件计数 | 切片、条件函数 | 数量 |
| `Sum(slice []T)` | 求和 | 可比较切片 | 总和 |
| `Max(slice []T)` / `Min(slice []T)` | 最大值/最小值 | 可比较切片 | 最值 |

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
| `DefaultConfig()` | 获取默认配置 | - | `Config` |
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
| `bus.WaitAsync()` | 等待异步处理完成 | - | - |
| `bus.Clear()` | 清空所有订阅 | - | - |

## 文件结构

```
sinCommon/
├── sinbyte/                  # 字节数组处理、类型转换
│   ├── byte.go            # 字节基本操作（反转、比较、克隆）
│   ├── convert.go         # 整数/浮点数与字节转换
│   ├── encode.go          # 十六进制编码/解码
│   └── util.go            # 分割拼接、查找统计、填充修剪
│
├── crypto/                # 加密和哈希
│   ├── crypto.go          # MD5/SHA 系列哈希
│   ├── hash.go            # 通用哈希接口
│   └── aes.go             # AES 128位 CBC 加密解密
│
├── sinhttp/                  # HTTP 客户端
│   ├── client.go          # GET/POST/代理请求
│   └── pool.go            # 连接池管理
│
├── log/                   # 日志系统
│   └── logger.go          # 基于 Zap 的高性能日志、按小时轮转
│
├── num/                   # 数字处理
│   └── number.go          # 精度控制、价格格式化、百分比
│
├── slice/                 # 切片操作（泛型）
│   └── slice.go           # 增删改查、过滤转换、统计
│
├── str/                   # 字符串处理
│   └── string.go          # 中文支持、命名转换、路径处理
│
├── sintime/                  # 时间处理
│   └── time.go            # 格式化、计算、周期 key
│
├── util/                  # 通用工具函数
│   └── utils.go           # 类型判断、空值检查、API 响应封装
│
├── async/                 # 异步任务管理器
│   └── async.go           # 信号量限流、超时控制、优雅关闭
│
├── dedup/                 # 周期性去重管理器
│   ├── config.go          # 配置管理（值语义，并发安全）
│   └── dedup.go           # 三级存储（Redis/文件/内存）
│
├── events/                # 事件总线
│   └── events.go          # 发布-订阅、异步处理、预定义事件类型
│
├── output/                # 通知输出
│   ├── dingding.go        # 钉钉通知
│   ├── email.go           # 邮件通知
│   ├── iyuu.go            # IYUU 通知
│   └── serverJ.go         # Server酱通知
│
├── singleflight/          # 单飞模式
│   ├── Call.go            # 调用结构体
│   └── CallGroup.go       # 调用组管理
│
└── README.md              # 项目说明
```

## 示例代码

### 完整的 Web 服务示例

```go
package main

import (
    "net/http"

    "github.com/898601566/sinCommon/log"
    "github.com/898601566/sinCommon/str"
    "github.com/898601566/sinCommon/util"
    "github.com/898601566/sinCommon/singleFlight"
)

func main() {
    // 设置日志目录
    log.SetLogDir("./logs")

    // 创建日志实例
    logger := log.NewSinLog("webapp")

    logger.InfoLog("启动 Web 服务")

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        logger.InfoLogf("收到请求: %s %s", r.Method, r.URL.Path)
        w.Write([]byte("Hello, World!"))
    })

    http.HandleFunc("/api/user/", func(w http.ResponseWriter, r *http.Request) {
        id := str.GetSplitLast(r.URL.Path, "/")
        logger.InfoLogf("查询用户: %s", id)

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
        apiJson := util.NewSuccessApiJson(util.StringMapAny{"id": data["id"], "name": data["name"]})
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

    "github.com/898601566/sinCommon/log"
    "github.com/898601566/sinCommon/singleFlight"
)

var (
    group   singleFlight.CallGroup
    cache   = make(map[string]string)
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
                log.ErrorLogf("Error: %v", err)
                return
            }
            log.InfoLogf("Got data: %s", data)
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

    "github.com/898601566/sinCommon/sinbyte"
)

func main() {
    // 整数转字节
    num := int32(123456)
    bytes := sinbyte.Int32ToBytes(num)
    fmt.Printf("整数转字节: %d -> %v\n", num, bytes)

    // 字节转整数
    restored := sinbyte.BytesToInt32(bytes)
    fmt.Printf("字节转整数: %v -> %d\n", bytes, restored)

    // 浮点数转字节
    f := float32(3.14159)
    bytes = sinbyte.Float32ToBytes(f)
    fmt.Printf("浮点数转字节: %f -> %v\n", f, bytes)

    // 字节转浮点数
    restoredF := sinbyte.BytesToFloat32(bytes)
    fmt.Printf("字节转浮点数: %v -> %f\n", bytes, restoredF)

    // 十六进制编码
    hexStr := sinbyte.BytesToHex([]byte{0x01, 0x02, 0xFF})
    fmt.Printf("字节转十六进制: %v -> %s\n", []byte{0x01, 0x02, 0xFF}, hexStr)

    // 十六进制解码
    data, _ := sinbyte.HexToBytes("0102FF")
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
5. **重名包**: `http`、`byte`、`time` 已加 `sin` 前缀（`sinhttp`、`sinbyte`、`sintime`），与标准库不冲突，直接导入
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
- 用于通知输出配置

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

## 代码贡献

欢迎为 sinCommon 项目贡献代码！在提交 PR 之前，请确保遵循以下规范：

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

## 许可

MIT License

## 更新日志

### v3.1 (最新)
- ✅ **重名包加 sin 前缀**：`http` → `sinhttp`、`byte` → `sinbyte`、`time` → `sintime`，彻底消除与标准库/内置类型的冲突，无需别名导入
- ✅ **统一包层级**：`pkg/` 下的 9 个子包全部移至模块根目录（如 `pkg/log` → `log`），与 `async`/`dedup` 等模块平级，导入路径更短
- ✅ **发布到 GitHub**：模块路径变更为 `github.com/898601566/sinCommon`，支持 `go get` 引入
- ✅ **文档重构**：全部示例改为真实的子包导入路径，修正与代码不符的 API 说明
- ✅ **重名包提示**：`http`、`byte`、`time` 子包提供别名导入示例

### v3.0
- ✅ **并发安全改造**：pkg/log 和 dedup/config 完成并发安全优化
- ✅ **锁分离设计**：避免死锁，提高并发性能
- ✅ **原子操作**：使用 atomic.Value 保护简单状态
- ✅ **值语义配置**：配置对象不可变，天然并发安全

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
  - 预定义事件类型

### v1.0.0
- ✅ 完善日志系统，支持按小时轮转和彩色输出
- ✅ 添加完整的加密哈希算法
- ✅ 添加字节操作工具
- ✅ 添加单飞模式实现
- ✅ 添加切片操作工具
- ✅ 完善字符串处理功能
- ✅ 添加数字处理工具
- ✅ 统一代码风格和注释规范
