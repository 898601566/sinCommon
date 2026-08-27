# HTTP 客户端使用示例

## 简介

sin/common 提供了简洁易用的 HTTP 客户端，支持：
- GET、POST 等 HTTP 方法
- 自动 JSON 序列化/反序列化
- 连接池管理
- 超时控制
- 自定义请求头

## 基础使用

### 1. GET 请求

```go
import "github.com/898601566/sinCommon"

// 简单 GET 请求
resp := common.Get("https://api.example.com/users")
fmt.Println(string(resp))

// 带查询参数
url := fmt.Sprintf("https://api.example.com/users?page=%d&limit=%d", 1, 10)
resp := common.Get(url)
```

### 2. POST 请求（JSON）

```go
// 发送 JSON 数据
data := map[string]any{
    "name":  "张三",
    "email": "zhangsan@example.com",
    "age":   25,
}

resp := common.Post("https://api.example.com/users", data, "application/json")
fmt.Println(string(resp))
```

### 3. 其他 HTTP 方法

```go
// PUT 请求
data := map[string]any{"status": "active"}
resp := common.Put("https://api.example.com/users/123", data)

// DELETE 请求
resp := common.Delete("https://api.example.com/users/123")

// PATCH 请求
data := map[string]any{"age": 26}
resp := common.Patch("https://api.example.com/users/123", data)
```

## 高级功能

### 4. 自定义请求头

```go
// 使用 Client 设置自定义头
headers := map[string]string{
    "Authorization": "Bearer your-token-here",
    "User-Agent":    "MyApp/1.0",
    "Accept":        "application/json",
}

client := &common.Client{}
resp, err := client.GetWithHeaders("https://api.example.com/profile", headers)
```

### 5. 连接池配置

```go
// 自定义连接池配置
client := &common.Client{
    Timeout: 30 * time.Second,
    MaxConnsPerHost: 100,
}

resp := client.Get("https://api.example.com/data")
```

### 6. 请求超时

```go
// 设置全局超时
client := &common.Client{
    Timeout: 10 * time.Second,
}

resp := client.Get("https://api.example.com/slow-api")
```

## 实际应用场景

### 1. REST API 调用

```go
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

// 获取用户列表
func GetUsers() ([]User, error) {
    resp := common.Get("https://api.example.com/users")

    var users []User
    if err := json.Unmarshal(resp, &users); err != nil {
        return nil, err
    }

    return users, nil
}

// 创建用户
func CreateUser(name, email string) (*User, error) {
    data := map[string]any{
        "name":  name,
        "email": email,
    }

    resp := common.Post("https://api.example.com/users", data, "application/json")

    var user User
    if err := json.Unmarshal(resp, &user); err != nil {
        return nil, err
    }

    return &user, nil
}

// 更新用户
func UpdateUser(id int, name string) (*User, error) {
    data := map[string]any{
        "name": name,
    }

    url := fmt.Sprintf("https://api.example.com/users/%d", id)
    resp := common.Put(url, data)

    var user User
    if err := json.Unmarshal(resp, &user); err != nil {
        return nil, err
    }

    return &user, nil
}

// 删除用户
func DeleteUser(id int) error {
    url := fmt.Sprintf("https://api.example.com/users/%d", id)
    common.Delete(url)
    return nil
}
```

### 2. 文件上传

```go
func UploadFile(filepath string) error {
    // 读取文件
    data, err := os.ReadFile(filepath)
    if err != nil {
        return err
    }

    // 上传（根据 API 要求调整 Content-Type）
    url := "https://api.example.com/upload"
    resp := common.Post(url, data, "application/octet-stream")

    fmt.Println("上传响应:", string(resp))
    return nil
}
```

### 3. Webhook 调用

```go
func SendWebhook(url, event string, payload any) error {
    data := map[string]any{
        "event":   event,
        "payload": payload,
        "timestamp": time.Now().Unix(),
    }

    resp := common.Post(url, data, "application/json")

    var result map[string]any
    if err := json.Unmarshal(resp, &result); err != nil {
        return err
    }

    if result["status"] != "success" {
        return fmt.Errorf("webhook failed: %v", result)
    }

    return nil
}

// 使用示例
err := SendWebhook("https://hooks.example.com/events", "user.created", map[string]any{
    "user_id": "12345",
    "name":    "张三",
})
```

### 4. 带认证的请求

```go
// Bearer Token 认证
func GetAuthenticatedData(accessToken string) ([]byte, error) {
    headers := map[string]string{
        "Authorization": fmt.Sprintf("Bearer %s", accessToken),
    }

    client := &common.Client{}
    resp, err := client.GetWithHeaders("https://api.example.com/protected", headers)
    if err != nil {
        return nil, err
    }

    return resp, nil
}

// API Key 认证
func GetWithAPIKey(apiKey string) ([]byte, error) {
    headers := map[string]string{
        "X-API-Key": apiKey,
    }

    client := &common.Client{}
    return client.GetWithHeaders("https://api.example.com/data", headers)
}
```

### 5. 重试机制

```go
func GetWithRetry(url string, maxRetries int) ([]byte, error) {
    var lastErr error

    for i := 0; i < maxRetries; i++ {
        resp := common.Get(url)

        // 检查响应状态（根据实际情况调整）
        if len(resp) > 0 {
            return resp, nil
        }

        lastErr = fmt.Errorf("empty response")
        time.Sleep(time.Duration(i+1) * time.Second)
    }

    return nil, fmt.Errorf("max retries exceeded: %v", lastErr)
}
```

### 6. 并发请求

```go
func FetchMultipleData(urls []string) ([][]byte, error) {
    results := make([][]byte, len(urls))
    errs := make(chan error, len(urls))

    var wg sync.WaitGroup
    for i, url := range urls {
        wg.Add(1)
        go func(idx int, u string) {
            defer wg.Done()
            results[idx] = common.Get(u)
        }(i, url)
    }

    wg.Wait()
    close(errs)

    // 检查错误
    for err := range errs {
        if err != nil {
            return nil, err
        }
    }

    return results, nil
}
```

## 错误处理

### 1. 基础错误处理

```go
func SafeAPICall(url string) ([]byte, error) {
    resp := common.Get(url)

    if resp == nil || len(resp) == 0 {
        return nil, fmt.Errorf("empty response from %s", url)
    }

    return resp, nil
}
```

### 2. JSON 错误处理

```go
type APIResponse struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
    Data    json.RawMessage `json:"data"`
}

func CallAPI(url string) (*APIResponse, error) {
    resp := common.Get(url)

    var result APIResponse
    if err := json.Unmarshal(resp, &result); err != nil {
        return nil, fmt.Errorf("parse failed: %w", err)
    }

    if !result.Success {
        return nil, fmt.Errorf("API error: %s", result.Message)
    }

    return &result, nil
}
```

## 性能优化

### 1. 复用连接池

```go
// 全局客户端
var httpClient = &common.Client{
    Timeout:        30 * time.Second,
    MaxConnsPerHost: 100,
}

func MakeRequest(url string) []byte {
    return httpClient.Get(url)
}
```

### 2. 批量请求

```go
func BatchGet(urls []string) [][]byte {
    results := make([][]byte, len(urls))

    for i, url := range urls {
        results[i] = common.Get(url)
    }

    return results
}
```

## 完整示例

```go
package main

import (
    "common"
    "encoding/json"
    "fmt"
    "log"
)

type Post struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Body   string `json:"body"`
    UserID int    `json:"userId"`
}

func main() {
    // 1. GET 请求 - 获取文章列表
    fmt.Println("=== 获取文章列表 ===")
    resp := common.Get("https://jsonplaceholder.typicode.com/posts")

    var posts []Post
    if err := json.Unmarshal(resp, &posts); err != nil {
        log.Fatal(err)
    }

    fmt.Printf("获取到 %d 篇文章\n", len(posts))

    // 2. GET 请求 - 获取单篇文章
    fmt.Println("\n=== 获取单篇文章 ===")
    resp = common.Get("https://jsonplaceholder.typicode.com/posts/1")

    var post Post
    if err := json.Unmarshal(resp, &post); err != nil {
        log.Fatal(err)
    }

    fmt.Printf("标题: %s\n", post.Title)

    // 3. POST 请求 - 创建新文章
    fmt.Println("\n=== 创建新文章 ===")
    newPost := map[string]any{
        "title":  "测试文章",
        "body":   "这是一篇测试文章",
        "userId": 1,
    }

    resp = common.Post(
        "https://jsonplaceholder.typicode.com/posts",
        newPost,
        "application/json",
    )

    var createdPost Post
    if err := json.Unmarshal(resp, &createdPost); err != nil {
        log.Fatal(err)
    }

    fmt.Printf("新文章 ID: %d\n", createdPost.ID)

    // 4. PUT 请求 - 更新文章
    fmt.Println("\n=== 更新文章 ===")
    updatedPost := map[string]any{
        "id":     1,
        "title":  "更新后的标题",
        "body":   "更新后的内容",
        "userId": 1,
    }

    resp = common.Put(
        "https://jsonplaceholder.typicode.com/posts/1",
        updatedPost,
    )

    fmt.Printf("更新响应: %s\n", string(resp))

    // 5. DELETE 请求 - 删除文章
    fmt.Println("\n=== 删除文章 ===")
    resp = common.Delete("https://jsonplaceholder.typicode.com/posts/1")
    fmt.Printf("删除响应: %s\n", string(resp))
}
```

## 最佳实践

### 1. 设置合理的超时

```go
// ❌ 不推荐：无限等待
resp := common.Get("https://slow-api.com")

// ✅ 推荐：设置超时
client := &common.Client{Timeout: 10 * time.Second}
resp := client.Get("https://slow-api.com")
```

### 2. 检查响应

```go
resp := common.Get(url)
if resp == nil || len(resp) == 0 {
    log.Printf("请求失败: %s\n", url)
    return
}
```

### 3. 使用连接池

```go
// ✅ 推荐：复用客户端
var apiClient = &common.Client{
    Timeout: 30 * time.Second,
}
```

### 4. 错误日志

```go
resp := common.Post(url, data, "application/json")
if len(resp) == 0 {
    common.ErrorLog("API 请求失败", "url", url)
    return
}
```
