# pkg/log - 高性能日志系统

## 概述

基于 zap 的高性能日志系统，支持控制台和文件双输出，按小时自动轮转。

**文件位置**: `sin/common/pkg/log/`

**复用价值**: ⭐⭐⭐⭐⭐

## 核心功能

- **高性能**: 基于 zap，零内存分配
- **双输出**: 同时输出到控制台和文件
- **自动轮转**: 按小时自动切割日志文件
- **彩色输出**: 控制台彩色日志
- **调用栈追踪**: 完整的异常堆栈信息
- **自定义回调**: 支持日志处理回调

## API 接口

### 全局日志函数

```go
func Print(v ...any)
func Printf(format string, v ...any)
func DebugLog(v ...any)
func InfoLog(v ...any)
func WarnLog(v ...any)
func ErrorLog(v ...any)
func FatalLog(v ...any)
func Panic(v ...any)
func Panicf(format string, v ...any)
func DebugLogf(format string, v ...any)
func InfoLogf(format string, v ...any)
func WarnLogf(format string, v ...any)
func ErrorLogf(format string, v ...any)
func FatalLogf(format string, v ...any)
```

### 日志实例

```go
type SinLog struct {
    // 创建日志实例
}

func NewSinLog(path string) *SinLog

// 实例方法
func (l *SinLog) Print(v ...any)
func (l *SinLog) Printf(format string, v ...any)
func (l *SinLog) DebugLog(v ...any)
func (l *SinLog) InfoLog(v ...any)
func (l *SinLog) WarnLog(v ...any)
func (l *SinLog) ErrorLog(v ...any)
func (l *SinLog) FatalLog(v ...any)
func (l *SinLog) Panic(v ...any)
func (l *SinLog) Panicf(format string, v ...any)
func (l *SinLog) DebugLogf(format string, v ...any)
func (l *SinLog) InfoLogf(format string, v ...any)
func (l *SinLog) WarnLogf(format string, v ...any)
func (l *SinLog) ErrorLogf(format string, v ...any)
func (l *SinLog) FatalLogf(format string, v ...any)
```

### 异常处理

```go
// 全局异常恢复函数
func RecoverTrace(r any)

// 全局 panic 函数（输出日志后 panic 程序）
func Panic(v ...any)
func Panicf(format string, v ...any)
```

### 配置管理

```go
func SetAfterInfo(after AfterInfo)
func SetLogDir(dir string) error
func SetDefaultLogDir() error
```

## 使用示例

### 使用全局日志

```go
package main

import "github.com/898601566/sinCommon/pkg/log"

func main() {
    // 设置日志目录
    log.SetLogDir("logs")

    // 记录日志
    log.InfoLog("服务启动")
    log.ErrorLogf("处理失败: %v", err)

    // 异常恢复
    defer func() {
        if r := recover(); r != nil {
            log.RecoverTrace(r)
        }
    }()
}
```

### 创建模块日志

```go
package main

import "github.com/898601566/sinCommon/pkg/log"

func main() {
    // 创建模块日志
    dbLogger := log.NewSinLog("database/queries")
    apiLogger := log.NewSinLog("api/handlers")

    dbLogger.InfoLog("数据库连接成功")
    apiLogger.ErrorLog("API 请求失败")
}
```

### 结构化日志

```go
// 带格式的日志
log.Infof("用户登录: userID=%d, ip=%s", userID, ip)

// 简单日志
log.Info("服务启动", "port", 8080)
```

## 日志文件格式

日志文件按小时自动轮转，格式：

```
logs/
├── module_20240115_09.log    # 2024-01-15 09:00-09:59
├── module_20240115_10.log    # 2024-01-15 10:00-10:59
└── module_20240115_11.log    # 2024-01-15 11:00-11:59
```

## 配置选项

### 通过环境变量配置

```bash
# 日志目录
export LOG_DIR=/var/log/myapp

# 日志级别 (debug/info/warn/error/fatal)
export LOG_LEVEL=info
```

### 代码配置

```go
import "github.com/898601566/sinCommon/pkg/log"

// 设置日志目录
log.SetLogDir("/var/log/myapp")

// 使用默认目录（当前目录/logs）
log.SetDefaultLogDir()

// 设置后置回调
log.SetAfterInfo(func(s string, i int) {
    // 自定义日志处理逻辑
    sendToMonitoring(s)
})
```

## 日志级别

| 级别 | 说明 | 使用场景 |
|-----|------|---------|
| Debug | 调试信息 | 开发环境 |
| Info | 一般信息 | 服务启动、关键操作 |
| Warn | 警告信息 | 降级服务、重试操作 |
| Error | 错误信息 | 异常、失败操作 |
| Fatal | 致命错误 | 无法继续运行 |
| Panic | 恐慌信息 | 需要堆栈追踪的异常 |

## 使用场景

1. **微服务** - 每个服务独立日志
2. **Web 应用** - 请求日志、错误追踪
3. **后台任务** - 定时任务日志
4. **调试工具** - 开发调试信息

## 注意事项

1. **性能考虑** - Debug 级别日志生产环境慎用
2. **磁盘空间** - 定期清理历史日志文件
3. **并发安全** - 全局日志函数是并发安全的
4. **异常恢复** - 使用 defer RecoverTrace() 捕获 panic
