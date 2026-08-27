# pkg/slice - 泛型切片组件

## 概述

提供类型安全的泛型切片操作函数，使用 Go 1.18+ 泛型实现。

**文件位置**: `sin/common/pkg/slice/`

**复用价值**: ⭐⭐⭐⭐⭐

## 核心功能

- **查找操作**: 查找元素、判断包含
- **转换操作**: 映射、过滤
- **聚合操作**: 求和、最大最小值
- **结构操作**: 去重、反转、分块
- **条件判断**: 判断任意、所有、计数

## API 接口

### 查找操作

```go
func Find[T comparable](slice []T, val T) (int, bool)
func Contains[T comparable](slice []T, val T) bool
func IndexOf[T comparable](slice []T, val T) int
func LastIndexOf[T comparable](slice []T, val T) int
```

### 条件判断

```go
func Any[T any](slice []T, predicate func(T) bool) bool
func All[T any](slice []T, predicate func(T) bool) bool
func None[T any](slice []T, predicate func(T) bool) bool
func Count[T any](slice []T, predicate func(T) bool) int
func CountBy[T comparable](slice []T, val T) int
```

### 转换操作

```go
func Map[T, U any](slice []T, mapper func(T) U) []U
func Filter[T any](slice []T, predicate func(T) bool) []T
func FilterNot[T any](slice []T, predicate func(T) bool) []T
```

### 数值操作

```go
func Sum[T cmp.Ordered](slice []T) T
func SumFunc[T any](slice []T, mapper func(T) int) int
func Product[T cmp.Ordered](slice []T) T
func Average[T cmp.Ordered](slice []T) float64
func Max[T cmp.Ordered](slice []T) T
func Min[T cmp.Ordered](slice []T) T
func MaxBy[T any](slice []T, less func(a, b T) bool) T
func MinBy[T any](slice []T, less func(a, b T) bool) T
```

### 结构操作

```go
func Unique[T comparable](slice []T) []T
func Reverse[T any](slice []T)
func ReverseSlice[T any](slice []T) []T
func Chunk[T any](slice []T, size int) [][]T
func Flatten[T any](slice [][]T) []T
func Shuffle[T any](slice []T) []T
```

## 使用示例

### 基本查找

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/pkg/slice"
)

func main() {
    numbers := []int{1, 2, 3, 4, 5}

    // 查找元素
    index, found := slice.Find(numbers, 3)
    fmt.Printf("位置: %d, 找到: %v\n", index, found)

    // 判断包含
    contains := slice.Contains(numbers, 3)
    fmt.Printf("包含3: %v\n", contains)
}
```

### 过滤和映射

```go
// 过滤偶数
numbers := []int{1, 2, 3, 4, 5, 6}
evens := slice.Filter(numbers, func(n int) bool {
    return n%2 == 0
})
// 结果: [2, 4, 6]

// 平方映射
squares := slice.Map(numbers, func(n int) int {
    return n * n
})
// 结果: [1, 4, 9, 16, 25, 36]
```

### 数值计算

```go
// 求和
total := slice.Sum(numbers)

// 平均值
avg := slice.Average(numbers)

// 最大最小值
max := slice.Max(numbers)
min := slice.Min(numbers)
```

### 结构操作

```go
// 去重
unique := slice.Unique([]int{1, 2, 2, 3, 3, 3})
// 结果: [1, 2, 3]

// 分块
chunks := slice.Chunk(numbers, 2)
// 结果: [[1,2], [3,4], [5,6]]

// 反转
slice.Reverse(numbers)
// 结果: [6, 5, 4, 3, 2, 1]

// 扁平化
nested := [][]int{{1, 2}, {3, 4}, {5}}
flat := slice.Flatten(nested)
// 结果: [1, 2, 3, 4, 5]
```

### 条件判断

```go
// 判断是否有偶数
hasEven := slice.Any(numbers, func(n int) bool {
    return n%2 == 0
})

// 判断是否全部大于0
allPositive := slice.All(numbers, func(n int) bool {
    return n > 0
})

// 统计偶数数量
evenCount := slice.Count(numbers, func(n int) bool {
    return n%2 == 0
})
```

### 复杂操作

```go
// 根据属性查找最大值
type Person struct {
    Name string
    Age  int
}

people := []Person{
    {"Alice", 25},
    {"Bob", 30},
    {"Charlie", 20},
}

// 找到年龄最大的人
oldest := slice.MaxBy(people, func(a, b Person) bool {
    return a.Age > b.Age
})
fmt.Printf("年龄最大: %s, %d 岁\n", oldest.Name, oldest.Age)
```

## 使用场景

1. **数据处理** - 数组/切片的转换和计算
2. **数据分析** - 统计、聚合、过滤
3. **算法实现** - 排序、搜索、去重
4. **业务逻辑** - 条件判断、数据验证

## 性能特点

- **泛型类型安全**: 编译时类型检查
- **高效实现**: 大部分函数只遍历一次
- **零分配**: 避免不必要的内存分配
- **链式调用**: 支持函数式编程风格

## 注意事项

1. **Go 版本**: 需要 Go 1.18+ 才能使用泛型
2. **有序类型**: Sum/Max/Min 等需要元素可比较
3. **性能考虑**: 复杂操作可能影响性能
4. **空切片**: 所有函数都能正确处理空切片
