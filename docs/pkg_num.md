# pkg/num - 数字处理组件

## 概述

提供精确的数字处理功能，支持价格智能格式化、百分比转换等。

**文件位置**: `sin/common/pkg/num/`

**复用价值**: ⭐⭐⭐⭐

## 核心功能

- **数学运算**: 求和、平均值、最大最小值
- **价格格式化**: 智能保留小数位
- **百分比转换**: 百分比与数值互转
- **范围检查**: 范围判断和限制
- **类型转换**: 进制转换、浮点处理

## API 接口

### 数学运算

```go
func Accumulate(num int) int
func Sum(values []float64) float64
func SumFloat(nums ...float64) float64
func Avg(values []float64) float64
func AvgSlice(numList ...float64) (float64, error)
```

### 最大最小值

```go
func MaxFloat(nums ...float64) float64
func MinFloat(nums ...float64) float64
func Abs(x int) int
func AbsFloat(x float64) float64
```

### 价格格式化

```go
func ToPriceS(price float64) string
func ToPrice(price float64) float64
```

### 进制转换

```go
func IntToHex(num int64) []byte
func HexToInt(data []byte) int64
```

### 浮点处理

```go
func RoundFloat(val float64, precision int) float64
func ToPercent(val float64, precision int) string
func FromPercent(percentStr string) (float64, error)
```

### 范围检查

```go
func InRange(value, min, max float64) bool
func Clamp(value, min, max float64) float64
```

## 使用示例

### 价格格式化

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/pkg/num"
)

func main() {
    // 智能价格格式化（自动调整小数位数）
    prices := []float64{123456.789, 12345.678, 1234.567, 123.456}

    for _, price := range prices {
        formatted := num.ToPriceS(price)
        fmt.Printf("价格: %s\n", formatted)
    }
}

// 输出:
// 价格: 123,457
// 价格: 12,346
// 价格: 1,235
// 价格: 123.5
```

### 百分比转换

```go
// 转换为百分比
value := 0.1234
percent := num.ToPercent(value, 2)
fmt.Printf("百分比: %s\n", percent)  // 12.34%

// 从百分比恢复
percentStr := "12.34%"
restored, _ := num.FromPercent(percentStr)
fmt.Printf("数值: %.4f\n", restored)  // 0.1234
```

### 范围检查和限制

```go
// 范围判断
if num.InRange(50, 0, 100) {
    fmt.Println("在范围内")
}

// 范围限制（超出范围时返回边界值）
clamped := num.Clamp(150, 0, 100)
fmt.Printf("限制后: %.0f\n", clamped)  // 100

clamped = num.Clamp(-10, 0, 100)
fmt.Printf("限制后: %.0f\n", clamped)  // 0
```

### 数学运算

```go
numbers := []float64{1.1, 2.2, 3.3, 4.4, 5.5}

// 求和
sum := num.Sum(numbers)
fmt.Printf("总和: %.2f\n", sum)  // 16.50

// 平均值
avg := num.Avg(numbers)
fmt.Printf("平均: %.2f\n", avg)  // 3.30

// 最大最小值
max := num.MaxFloat(1.1, 2.2, 3.3, 4.4, 5.5)
min := num.MinFloat(1.1, 2.2, 3.3, 4.4, 5.5)
fmt.Printf("最大: %.1f, 最小: %.1f\n", max, min)  // 最大: 5.5, 最小: 1.1
```

### 浮点处理

```go
// 四舍五入
value := 123.456789
rounded := num.RoundFloat(value, 2)
fmt.Printf("保留2位小数: %.2f\n", rounded)  // 123.46

// 绝对值
abs := num.AbsFloat(-123.45)
fmt.Printf("绝对值: %.2f\n", abs)  // 123.45
```

## 价格格式化规则

| 价格范围 | 格式化示例 | 说明 |
|---------|-----------|------|
| >= 10,000 | 123,457 | 不保留小数，千分位分隔 |
| >= 1,000 | 12,346 | 保留1位小数，千分位分隔 |
| >= 100 | 1,235 | 保留2位小数，千分位分隔 |
| >= 10 | 12.3 | 保留1位小数 |
| < 10 | 1.23 | 保留2位小数 |

## 使用场景

1. **金融应用** - 价格显示、金额格式化
2. **数据分析** - 统计计算、数据验证
3. **电商系统** - 商品价格、折扣计算
4. **科学计算** - 数值范围检查、精度控制

## 注意事项

1. **精度丢失** - 浮点运算可能有精度问题
2. **边界值** - 检查输入范围避免溢出
3. **百分号** - FromPercent 需要正确的格式
4. **千分位** - ToPriceS 自动添加千分位分隔符
