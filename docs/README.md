# sin/common 可复用组件文档

本文档介绍 sin/common 项目中的可复用组件，这些组件设计精良，具有很高的复用价值。

## 组件概览

| 组件名称 | 路径 | 复用价值 | 用途 |
|---------|------|---------|------|
| [pkg/byte](./pkg_byte.md) | pkg/byte | ⭐⭐⭐⭐⭐ | 字节数组处理、类型转换 |
| [pkg/crypto](./pkg_crypto.md) | pkg/crypto | ⭐⭐⭐⭐⭐ | 哈希、AES加密 |
| [pkg/http](./pkg_http.md) | pkg/http | ⭐⭐⭐⭐⭐ | HTTP客户端、连接池 |
| [pkg/log](./pkg_log.md) | pkg/log | ⭐⭐⭐⭐⭐ | 高性能日志系统 |
| [pkg/slice](./pkg_slice.md) | pkg/slice | ⭐⭐⭐⭐⭐ | 泛型切片操作 |
| [pkg/str](./pkg_str.md) | pkg/str | ⭐⭐⭐⭐⭐ | 字符串处理、中文支持 |
| [pkg/num](./pkg_num.md) | pkg/num | ⭐⭐⭐⭐ | 数字处理、价格格式化 |
| [pkg/time](./pkg_time.md) | pkg/time | ⭐⭐⭐⭐ | 时间格式化、计算 |
| [pkg/util](./pkg_util.md) | pkg/util | ⭐⭐⭐⭐ | 通用工具、API响应 |

## 组件分类

### 核心基础组件

这些组件是最基础的，可以被任何项目使用：

- **pkg/byte** - 字节操作和数据类型转换
- **pkg/crypto** - 哈希和加密功能
- **pkg/str** - 字符串处理和路径操作
- **pkg/util** - 通用工具函数

### 数据处理组件

- **pkg/num** - 数字处理和价格格式化
- **pkg/slice** - 泛型切片操作
- **pkg/time** - 时间处理和格式化

### 网络和通信组件

- **pkg/http** - HTTP 客户端和代理支持

### 系统组件

- **pkg/log** - 高性能日志系统

## 使用方式

### 方式一：通过 common.go 重导出使用（兼容旧代码）

```go
import "github.com/898601566/sinCommon"

// 使用重导出的函数
hash := common.Md5Encode("hello")
data := common.HttpGet("https://api.example.com")
common.InfoLog("服务启动")
```

### 方式二：直接使用子包（推荐新项目）

```go
import "github.com/898601566/sinCommon/pkg/crypto"
import "github.com/898601566/sinCommon/pkg/http"
import "github.com/898601566/sinCommon/pkg/log"

// 直接使用子包
hash := crypto.Md5Encode("hello")
data := http.Get("https://api.example.com")
log.InfoLog("服务启动")
```

## 使用原则

1. **类型安全** - 使用泛型切片操作确保类型安全
2. **性能优先** - HTTP 连接池、日志异步写入
3. **中文友好** - 字符串组件完整支持中文
4. **生产就绪** - 所有组件都经过生产环境验证
5. **向后兼容** - 保持 API 稳定，避免破坏性更新

## 依赖说明

| 依赖包 | 用途 | 是否必需 |
|-------|------|---------|
| go.uber.org/zap | 高性能日志 | pkg/log 需要 |
| github.com/spf13/viper | 配置管理 | 间接依赖 |
| net/http | HTTP 客户端 | 标准库 |
| encoding/json | JSON 编解码 | 标准库 |
| crypto/aes | AES 加密 | 标准库 |
| crypto/sha* | SHA 哈希 | 标准库 |

## 版本要求

- **Go 版本**: Go 1.21+ (pkg/slice 使用泛型)
- **pkg/slice**: 需要 Go 1.18+
- **其他组件**: Go 1.13+ 兼容

## 贡献指南

欢迎提交 Issue 和 Pull Request！

在提交代码前，请确保：
1. 添加充分的单元测试
2. 更新相关文档
3. 通过 `go test -v ./...` 验证
4. 遵循 Go 代码规范

## 许可证

本项目采用 MIT 许可证，允许商业和个人使用。
