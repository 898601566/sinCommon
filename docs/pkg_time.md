# pkg/time - 时间处理组件

## 概述

提供统一的时间格式化和处理功能，支持日期计算、比较等操作。

**文件位置**: `sin/common/pkg/time/`

**复用价值**: ⭐⭐⭐⭐

## 核心功能

- **时间格式化**: 日期、时间、日期时间格式转换
- **时间计算**: 天数、小时数加减
- **日期比较**: 同日判断、今天判断
- **周期计算**: 12小时周期key生成

## API 接口

### 获取当前时间

```go
func CurrentDate() string     // "2006-01-02"
func CurrentDateTime() string  // "2006-01-02 15:04:05"
func CurrentTime() string      // "15:04:05"
func CurrentPeriodKey() string // "2006-01-02-00" 或 "2006-01-02-12"
```

### 时间格式化

```go
func FormatDate(t time.Time) string     // "2006-01-02"
func FormatDateTime(t time.Time) string // "2006-01-02 15:04:05"
func FormatTime(t time.Time) string     // "15:04:05"
```

### 时间计算

```go
func AddDays(t time.Time, days int) time.Time
func AddHours(t time.Time, hours int) time.Time
```

### 日期比较

```go
func IsSameDay(t1, t2 time.Time) bool
func IsToday(t time.Time) bool
func DaysBetween(t1, t2 time.Time) int
```

### UTC 时间

```go
func GetUTCTime(customTimeStr string) (time.Time, error)
```

## 使用示例

### 获取时间字符串

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/pkg/time"
)

func main() {
    // 获取当前日期
    date := time.CurrentDate()
    fmt.Printf("日期: %s\n", date)  // 2024-01-15

    // 获取当前日期时间
    datetime := time.CurrentDateTime()
    fmt.Printf("日期时间: %s\n", datetime)  // 2024-01-15 09:30:00

    // 获取当前时间
    currentTime := time.CurrentTime()
    fmt.Printf("时间: %s\n", currentTime)  // 09:30:00
}
```

### 时间格式化

```go
import "time"

now := time.Now()

// 格式化为日期
dateStr := time.FormatDate(now)
fmt.Printf("日期: %s\n", dateStr)  // 2024-01-15

// 格式化为日期时间
datetimeStr := time.FormatDateTime(now)
fmt.Printf("日期时间: %s\n", datetimeStr)  // 2024-01-15 09:30:00

// 格式化为时间
timeStr := time.FormatTime(now)
fmt.Printf("时间: %s\n", timeStr)  // 09:30:00
```

### 时间计算

```go
now := time.Now()

// 加减天数
tomorrow := time.AddDays(now, 1)
yesterday := time.AddDays(now, -1)
nextWeek := time.AddDays(now, 7)

fmt.Printf("明天: %s\n", time.FormatDate(tomorrow))
fmt.Printf("昨天: %s\n", time.FormatDate(yesterday))
fmt.Printf("下周: %s\n", time.FormatDate(nextWeek))

// 加减小时
inTwoHours := time.AddHours(now, 2)
twoHoursAgo := time.AddHours(now, -2)
```

### 日期比较

```go
now := time.Now()
someTime := time.Date(2024, 1, 15, 9, 30, 0, 0, time.Local)

// 判断是否同一天
if time.IsSameDay(now, someTime) {
    fmt.Println("是同一天")
}

// 判断是否今天
if time.IsToday(someTime) {
    fmt.Println("是今天")
}

// 计算天数差
days := time.DaysBetween(someTime, now)
fmt.Printf("相差天数: %d\n", days)
```

### 12小时周期

```go
// 获取当前12小时周期key
periodKey := time.CurrentPeriodKey()

// 早上 09:30 返回 "2024-01-15-00"
// 下午 15:30 返回 "2024-01-15-12"

// 用于缓存key
cacheKey := fmt.Sprintf("data_%s", periodKey)
```

### UTC 时间

```go
// 解析时间并转换为UTC
customTime := "2024-01-15 09:30:00"
utcTime, err := time.GetUTCTime(customTime)
if err != nil {
    log.ErrorLogf("时间解析失败: %v", err)
    return
}
fmt.Printf("UTC时间: %s\n", time.FormatDateTime(utcTime))
```

## 使用场景

1. **日志文件命名** - 按日期分割日志文件
2. **数据缓存** - 使用周期key作为缓存键
3. **日期计算** - 计算截止日期、历史数据
4. **定时任务** - 判断任务执行时间

## 时间格式

| 格式 | 说明 | 示例 |
|-----|------|------|
| 2006-01-02 | 日期 | 2024-01-15 |
| 15:04:05 | 时间 | 09:30:00 |
| 2006-01-02 15:04:05 | 日期时间 | 2024-01-15 09:30:00 |
| 2006-01-02-00 | 12小时周期（上午） | 2024-01-15-00 |
| 2006-01-02-12 | 12小时周期（下午） | 2024-01-15-12 |

## 注意事项

1. **时区** - 所有函数使用本地时区
2. **格式常量** - 使用 Go 内置格式常量（DateOnly、TimeOnly、DateTime）
3. **UTC转换** - GetUTCTime 假设输入为东八区时间
4. **周期划分** - 00:00-11:59 为上午周期，12:00-23:59 为下午周期
