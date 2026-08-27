# pkg/byte - 字节操作组件

## 概述

提供高效的字节数组处理功能，支持类型转换、分割拼接、填充修剪等操作。

**文件位置**: `sin/common/pkg/byte/`

**复用价值**: ⭐⭐⭐⭐⭐

## 核心功能

- **基本操作**: 反转、比较、克隆
- **类型转换**: 字节与各种数据类型转换（支持大端序）
- **分割拼接**: 字节数组分割和拼接
- **查找统计**: 字节查找、位置统计、计数
- **填充修剪**: 左右填充、空白修剪

## API 接口

### 基本操作

```go
func ReverseBytes(data []byte)
func IsBytesEmpty(data []byte) bool
func BytesEqual(a, b []byte) bool
func CloneBytes(data []byte) []byte
```

### 类型转换

```go
// 整数转换
func BytesToInt16(data []byte) int16
func BytesToUint16(data []byte) uint16
func BytesToInt32(data []byte) int32
func BytesToUint32(data []byte) uint32
func BytesToInt64(data []byte) int64
func BytesToUint64(data []byte) uint64

// 反向转换
func Int16ToBytes(val int16) []byte
func Uint16ToBytes(val uint16) []byte
func Int32ToBytes(val int32) []byte
func Uint32ToBytes(val uint32) []byte
func Int64ToBytes(val int64) []byte
func Uint64ToBytes(val uint64) []byte

// 浮点转换
func Float32ToBytes(val float32) []byte
func BytesToFloat32(data []byte) float32
func Float64ToBytes(val float64) []byte
func BytesToFloat64(data []byte) float64
```

### 编码转换

```go
func BytesToHex(data []byte) string
func HexToBytes(hexStr string) ([]byte, error)
func MustHexToBytes(hexStr string) []byte
```

### 分割和拼接

```go
func SplitBytes(data []byte, chunkSize int) [][]byte
func ConcatBytes(data ...[]byte) []byte
```

### 查找和统计

```go
func IndexByte(data []byte, target byte) int
func LastIndexByte(data []byte, target byte) int
func CountBytes(data []byte, target byte) int
```

### 填充和修剪

```go
func PadLeft(data []byte, length int, padByte byte) []byte
func PadRight(data []byte, length int, padByte byte) []byte
func TrimLeft(data []byte, cutset byte) []byte
func TrimRight(data []byte, cutset byte) []byte
func Trim(data []byte, cutset byte) []byte
```

## 使用示例

### 数据序列化

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/pkg/byte"
)

func main() {
    // 将 int32 转换为字节
    value := int32(123456)
    data := byte.Int32ToBytes(value)
    fmt.Printf("字节: %v\n", data)

    // 从字节恢复
    restored := byte.BytesToInt32(data)
    fmt.Printf("恢复值: %d\n", restored)
}
```

### 字节分割

```go
data := []byte{1, 2, 3, 4, 5, 6, 7, 8}
chunks := byte.SplitBytes(data, 2)
// 结果: [[1,2], [3,4], [5,6], [7,8]]
```

### 填充操作

```go
data := []byte{1, 2, 3}
padded := byte.PadLeft(data, 6, 0x00)
// 结果: [0, 0, 0, 1, 2, 3]
```

### 哈希转换

```go
data := []byte{0x01, 0x02, 0x03}
hexStr := byte.BytesToHex(data)
// 结果: "010203"
```

## 使用场景

1. **网络协议** - TCP/UDP 数据包解析
2. **二进制文件** - 自定义文件格式处理
3. **加密通信** - 密钥和数据的字节级操作
4. **嵌入式系统** - 与硬件设备通信

## 注意事项

1. **字节序** - 所有转换函数使用大端序（Big Endian）
2. **边界检查** - 调用转换函数前确保数据长度足够
3. **原地修改** - ReverseBytes 是原地操作，会修改原数据
4. **安全比较** - BytesEqual 使用恒定时间比较，防止时序攻击
