# 日志系统使用示例

## 简介

sin/common 提供了基于 Uber Zap 的高性能日志系统，支持结构化日志、日志轮转、多输出等功能。

## 基础使用

### 1. 初始化日志系统

```go
import "github.com/898601566/sinCommon"

// 初始化日志系统（默认配置）
common.InitLog()

// 自定义配置初始化
common.InitLogWithConfig(&common.LogConfig{
    Level:      "info",
    Filename:   "logs/app.log",
    MaxSize:    100,    // MB
    MaxBackups: 3,
    MaxAge:     28,     // days
    Compress:   true,
})
```

### 2. 日志级别

```go
// Debug 级别
common.DebugLog("调试信息", "变量值", value)

// Info 级别
common.InfoLog("普通信息", "操作", "登录")

// Warn 级别
common.WarnLog("警告信息", "状态", "连接超时")

// Error 级别
common.ErrorLog("错误信息", "错误", err)

// Fatal 级别（会退出程序）
common.FatalLog("致命错误", "原因", "配置文件缺失")
```

### 3. Printf 风格日志

```go
// 使用 Printf 格式化
common.Printf("用户 %s 登录成功，IP: %s", username, ip)
common.Errorf("操作失败: %v", err)
```

## 高级功能

### 4. 条件日志

```go
// 使用 with 条件
if common.IsDebugEnabled() {
    common.DebugLog("详细调试信息", "数据", complexData)
}
```

### 5. 日志轮转

日志系统自动处理日志轮转：
- 单个文件超过 `MaxSize` MB 时自动切割
- 保留最多 `MaxBackups` 个历史文件
- 超过 `MaxAge` 天的文件自动删除
- 可选择压缩历史文件

### 6. 日志配置示例

```go
// 开发环境配置
devConfig := &common.LogConfig{
    Level:      "debug",
    Filename:   "",
    MaxSize:    100,
    MaxBackups: 3,
    MaxAge:     7,
    Compress:   false,
}

// 生产环境配置
prodConfig := &common.LogConfig{
    Level:      "info",
    Filename:   "/var/log/app/app.log",
    MaxSize:    500,
    MaxBackups: 10,
    MaxAge:     30,
    Compress:   true,
}
```

## 最佳实践

### 1. 使用结构化字段

```go
// 推荐：使用键值对
common.InfoLog("用户操作",
    "user_id", userID,
    "action", "create_order",
    "order_id", orderID,
)

// 避免：字符串拼接
common.InfoLog(fmt.Sprintf("用户 %s 执行了操作 %s", userID, action))
```

### 2. 错误日志处理

```go
// 推荐：传递 error 对象
if err := db.Save(data); err != nil {
    common.ErrorLog("保存数据失败",
        "table", "users",
        "user_id", userID,
        "error", err,
    )
    return err
}
```

### 3. 性能考虑

```go
// 对于高频日志，可以先检查日志级别
if common.IsInfoEnabled() {
    // 复杂的计算
    result := complexCalculation()
    common.InfoLog("计算结果", "value", result)
}
```

## 完整示例

```go
package main

import (
    "common"
)

func main() {
    // 初始化日志
    common.InitLog()

    // 记录应用启动
    common.InfoLog("应用启动", "version", "1.0.0")

    // 处理用户请求
    if err := handleUserRequest(); err != nil {
        common.ErrorLog("处理请求失败", "error", err)
    }

    // 记录应用关闭
    common.InfoLog("应用关闭")
}

func handleUserRequest() error {
    userID := "user123"
    common.DebugLog("开始处理请求", "user_id", userID)

    // 业务逻辑...

    common.InfoLog("请求处理完成", "user_id", userID)
    return nil
}
```

## 配置文件支持

日志系统支持通过 Viper 从配置文件读取：

```yaml
log:
  level: info
  filename: logs/app.log
  maxsize: 100
  maxbackups: 3
  maxage: 28
  compress: true
```

## 性能基准

基于 Uber Zap，日志系统性能优异：
- 结构化日志：约 1000 ns/op
- 简单日志：约 500 ns/op
- 零分配日志（使用字段）
