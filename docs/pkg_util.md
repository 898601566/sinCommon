# pkg/util - 通用工具组件

## 概述

提供通用工具函数和标准化API响应结构。

**文件位置**: `sin/common/pkg/util/`

**复用价值**: ⭐⭐⭐⭐

## 核心功能

- **API响应**: 标准化的JSON响应结构
- **类型判断**: 类型检查和比较
- **数值处理**: 零值检查、通用比较

## API 接口

### 类型判断

```go
func GetType(v any) string
func IsNil(v any) bool
func IsZero(v any) bool
func Equal(a, b any) bool
func NotEqual(a, b any) bool
func CopyValue(src any) any
```

### API响应

```go
type ApiJson struct {
    Code int                    `json:"code"`
    Msg  string                 `json:"msg"`
    Data map[string]any `json:"data"`
}

// 创建响应
func NewSuccessApiJson(msg string, data map[string]any) *ApiJson
func NewFailApiJson(msg string) *ApiJson
func NewApiJson(code int, msg string, data map[string]any) *ApiJson
```

## 使用示例

### 类型判断

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/pkg/util"
)

func main() {
    var nilPtr *string
    var zeroInt = 0
    var emptyStr = ""

    // nil 检查
    fmt.Printf("nilPtr是nil: %v\n", util.IsNil(nilPtr))  // true
    fmt.Printf("zeroInt是零: %v\n", util.IsZero(zeroInt))  // true
    fmt.Printf("emptyStr是零: %v\n", util.IsZero(emptyStr))  // false

    // 获取类型
    fmt.Printf("类型: %s\n", util.GetType(123))       // int
    fmt.Printf("类型: %s\n", util.GetType("hello"))   // string
    fmt.Printf("类型: %s\n", util.GetType(time.Now())) // time.Time

    // 值比较
    fmt.Printf("相等: %v\n", util.Equal(1, 1))           // true
    fmt.Printf("不等: %v\n", util.NotEqual("a", "b"))   // true
}
```

### API响应

```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "github.com/898601566/sinCommon/pkg/util"
)

func handler(w http.ResponseWriter, r *http.Request) {
    // 成功响应
    data := map[string]any{
        "user_id": 123,
        "name":    "John Doe",
    }
    response := util.NewSuccessApiJson("操作成功", data)

    // 失败响应
    // response := util.NewFailApiJson("操作失败")

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}
```

### 值拷贝

```go
original := map[string]int{"a": 1, "b": 2}
copy := util.CopyValue(original)

// 修改拷贝不影响原值
copy.(map[string]int)["a"] = 999
// original 仍然是 {"a": 1, "b": 2}
```

## 响应格式

### 成功响应

```json
{
  "code": 0,
  "msg": "操作成功",
  "data": {
    "user_id": 123,
    "name": "John Doe"
  }
}
```

### 失败响应

```json
{
  "code": 1,
  "msg": "操作失败",
  "data": {}
}
```

## 使用场景

1. **Web API** - 标准化API响应格式
2. **数据处理** - 类型检查和值比较
3. **单元测试** - 值比较和类型验证
4. **通用工具** - 常用工具函数

## 注意事项

1. **类型比较** - Equal 支持基本类型和部分复合类型
2. **nil 检查** - IsNil 可以安全检查各种类型的nil值
3. **零值检查** - IsZero 检查零值、空切片、空map等
4. **深拷贝** - CopyValue 对引用类型进行深拷贝
