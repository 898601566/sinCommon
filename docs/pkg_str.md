# pkg/str - 字符串处理组件

## 概述

提供强大的字符串处理功能，完整支持中文，路径处理便捷高效。

**文件位置**: `sin/common/pkg/str/`

**复用价值**: ⭐⭐⭐⭐⭐

## 核心功能

- **中文支持**: 正确的中文字符长度计算和截取
- **路径处理**: URL 路径提取、端口解析
- **字符串操作**: 分割、拼接、清理、格式化
- **高性能**: 使用 strings.Builder 优化拼接性能

## API 接口

### 长度计算

```go
func GetStringLength(s string) int
func FirstNChars(s string, n int) string
func LastNChars(s string, n int) string
```

### 字符串判断

```go
func IsBlank(str string) bool
func IsNotBlank(str string) bool
func IsAnyBlank(strs ...string) bool
func IsAllBlank(strs ...string) bool
func StartsWithIgnoreCase(s, prefix string) bool
func EndsWithIgnoreCase(s, suffix string) bool
func ContainsIgnoreCase(s, substr string) bool
```

### 默认值

```go
func DefaultIfBlank(s, defaultValue string) string
func DefaultIfEmpty(s, defaultValue string) string
```

### 分割和拼接

```go
func SplitStr(s, sep string) []string
func SplitAndTrim(s, sep string) []string
func Join(strings []string, sep string) string
```

### 转换和清理

```go
func ToLowerCase(s string) string
func ToUpperCase(s string) string
func SwapCase(s string) string
func TrimSpace(s string) string
func CleanSymbol(s string) string
func StripTags(s string) string
```

### 命名格式

```go
func ToCamelCase(s string) string
func ToSnakeCase(s string) string
func ToKebabCase(s string) string
```

### 替换操作

```go
func ReplaceAll(s, old, new string) string
func ReplaceOnce(s, old, new string) string
func CountStr(s, substr string) int
func ReverseStr(s string) string
```

### 路径处理

```go
func PathToList(pathPattern string) []string
func ExtractPath(rawURL string) string
func GetPort(addr string) string
```

### 高级功能

```go
func ToListMap(input, listSep, mapSep string) map[string]string
func GetSplitFirst(s, sep string) string
func GetNumDirection(s string) string
func Connect(stringList ...string) string
```

## 使用示例

### 中文处理

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/pkg/str"
)

func main() {
    text := "你好世界Go语言"

    // 中文字符长度
    length := str.GetStringLength(text)
    fmt.Printf("字符数: %d\n", length)  // 输出: 8

    // 获取前4个字符
    first4 := str.FirstNChars(text, 4)
    fmt.Printf("前4个字符: %s\n", first4)  // 输出: 你好世界

    // 获取后2个字符
    last2 := str.LastNChars(text, 2)
    fmt.Printf("后2个字符: %s\n", last2)  // 输出: 言语
}
```

### 路径处理

```go
// URL路径提取
rawURL := "https://example.com/api/v1/users/123"
path := str.ExtractPath(rawURL)
fmt.Printf("提取路径: %s\n", path)  // /api/v1/users/123

// 路径模式解析
pattern := "/api/v1/*"
parts := str.PathToList(pattern)
fmt.Printf("路径列表: %v\n", parts)  // [api v1 users *]

// 端口提取
addr := "localhost:8080"
port := str.GetPort(addr)
fmt.Printf("端口: %s\n", port)  // 8080
```

### 字符串分割和拼接

```go
// 分割
data := "name:John age:30 city:NYC"
parts := str.ToListMap(data, " ", ":")
// 结果: {"name": "John", "age": "30", "city": "NYC"}

// 拼接（高性能）
parts := []string{"Hello", "World", "Go"}
result := str.Connect(parts...)
// 结果: "HelloWorldGo"
```

### 命名格式转换

```go
// 转换为驼峰命名
snake := "user_profile_name"
camel := str.ToCamelCase(snake)
// 结果: UserProfileName

// 转换为蛇形命名
camel := "UserProfileName"
snake := str.ToSnakeCase(camel)
// 结果: user_profile_name

// 转换为短横线命名
camel := "UserProfileName"
kebab := str.ToKebabCase(camel)
// 结果: user-profile-name
```

### 字符串清理

```go
// 清理特殊符号
dirty := "Hello!!! World???"
clean := str.CleanSymbol(dirty)
// 结果: Hello World

// 去除HTML标签
html := "<p>Hello <b>World</b></p>"
text := str.StripTags(html)
// 结果: Hello World
```

### 条件判断

```go
// 空值检查
str.IsEmpty("text")      // false
str.IsBlank("   ")        // true
str.IsAnyBlank("", "a")  // true

// 忽略大小写比较
str.StartsWithIgnoreCase("HelloWorld", "hello")  // true
str.EndsWithIgnoreCase("HelloWorld", "LD")        // true
str.ContainsIgnoreCase("HelloWorld", "LO")        // true
```

## 使用场景

1. **Web 开发** - 路径解析、参数处理
2. **中文处理** - 中文文本截取、长度计算
3. **数据清洗** - 特殊字符清理、格式转换
4. **API 开发** - 命名格式转换、参数验证

## 注意事项

1. **中文编码** - 确保使用 UTF-8 编码
2. **性能优化** - 大量拼接使用 Connect 而不是 +
3. **路径分隔符** - Windows 使用 \，Linux/macOS 使用 /
4. **空值处理** - IsBlank/IsNotBlank 更健壮
