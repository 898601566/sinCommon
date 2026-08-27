# pkg/http - HTTP 客户端组件

## 概述

提供高性能的 HTTP 客户端功能，支持连接池、代理、自动重试等功能。

**文件位置**: `sin/common/pkg/http/`

**复用价值**: ⭐⭐⭐⭐⭐

## 核心功能

- **共享客户端**: 内置连接池，复用 TCP 连接
- **代理支持**: 支持 HTTP/HTTPS 代理
- **自动重试**: 失败自动重试机制
- **Gzip 解压**: 自动解压响应内容
- **性能监控**: 记录请求耗时

## API 接口

### 基础请求

```go
func Get(url string) []byte
func Post(url string, data any, contentType string) []byte
func RequestByClient(req *http.Request, client *http.Client) []byte
func ProxyGet(url string, header map[string]string) []byte
```

### 客户端获取

```go
func GetSharedClient() *http.Client
func GetSharedProxyClient() *http.Client
```

## 使用示例

### GET 请求

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/pkg/http"
)

func main() {
    // 简单 GET 请求
    data := http.Get("https://api.example.com/users")
    fmt.Printf("响应: %s\n", string(data))
}
```

### POST 请求

```go
// POST JSON 数据
payload := map[string]any{
    "name":  "John Doe",
    "email": "john@example.com",
}

data := http.Post("https://api.example.com/users", payload, "application/json")
```

### 使用代理

```go
// 带自定义 Header 的代理请求
headers := map[string]string{
    "User-Agent": "MyApp/1.0",
    "Authorization": "Bearer token123",
}

data := http.ProxyGet("https://api.example.com/data", headers)
```

### 自定义客户端

```go
import (
    "net/http"
    "time"
    "github.com/898601566/sinCommon/pkg/http"
)

// 创建自定义客户端
client := &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}

// 创建请求
req, _ := http.NewRequest("GET", "https://api.example.com", nil)
req.Header.Set("User-Agent", "MyApp/1.0")

// 发送请求
data := http.RequestByClient(req, client)
```

### 使用共享客户端

```go
// 获取共享客户端（推荐）
client := http.GetSharedClient()

// 创建请求
req, _ := http.NewRequest("GET", "https://api.example.com", nil)

// 使用共享客户端发送请求
resp, err := client.Do(req)
if err != nil {
    // 处理错误
}
defer resp.Body.Close()

body, _ := io.ReadAll(resp.Body)
```

## 代理配置

通过环境变量配置代理：

```bash
# 设置代理
export PROXY_URL=http://proxy.example.com:8080

# 设置代理认证（如果需要）
export PROXY_USERNAME=username
export PROXY_PASSWORD=password
```

## 性能优化

### 连接池配置

```go
client := &http.Client{
    Transport: &http.Transport{
        MaxIdleConns:        100,              // 最大空闲连接数
        MaxIdleConnsPerHost: 10,               // 每个主机的最大空闲连接
        IdleConnTimeout:     90 * time.Second, // 空闲连接超时
        TLSHandshakeTimeout: 10 * time.Second, // TLS 握手超时
        ExpectContinueTimeout: 1 * time.Second, // Expect: 100-continue 超时
    },
    Timeout: 30 * time.Second,
}
```

### 重试机制

```go
// ProxyGet 内置重试机制
// 自动重试 3 次，每次间隔 1 秒
data := http.ProxyGet(url, headers)
```

## 使用场景

1. **微服务通信** - 服务间 HTTP 调用
2. **API 集成** - 调用第三方 API
3. **数据采集** - 抓取网页数据
4. **代理请求** - 通过代理访问外部资源

## 注意事项

1. **超时设置** - 始终设置合理的超时时间
2. **连接复用** - 优先使用共享客户端
3. **资源清理** - 确保响应体被关闭
4. **错误处理** - 检查并处理所有错误
5. **代理配置** - 使用前确保代理可用
